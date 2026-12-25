<template>
	<view class="page">
		<TopSafeHeader title="饮食记录">
			<template #right>
				<view class="header-action-pill" @tap="goToPlan">
					<AppleIcon name="target" color="#0062CE" :size="24" />
					<text class="header-action">饮食方案</text>
				</view>
			</template>
		</TopSafeHeader>

		<!-- 日期切换条 -->
		<view class="date-switcher">
			<view class="ds-btn" @tap="shiftSelectedDate(-1)"><text>‹ 前一天</text></view>
			<picker mode="date" :value="selectedDate" :end="todayKey" @change="onPickDate">
				<view class="ds-center">
					<AppleIcon name="calendar" color="#0062CE" :size="26" />
					<text class="ds-label tabular-nums">{{ selectedDateLabel }}</text>
				</view>
			</picker>
			<view class="ds-btn" :class="{ disabled: isTodaySelected }" @tap="shiftSelectedDate(1)">
				<text>后一天 ›</text>
			</view>
		</view>

		<!-- 今日概览 — 有方案时显示饼图 + 剩余额度 + 三大营养素进度条 -->
		<view class="today-card" v-if="hasPlan">
			<view class="pie-area">
				<view class="pie-chart" :style="pieStyle">
					<view class="pie-center">
						<text class="pie-val">{{ todayCal }}</text>
						<text class="pie-unit">kcal</text>
					</view>
				</view>
				<text class="pie-sub" :class="{ over: remainingCal < 0 }">
					{{ remainingCal >= 0 ? `还剩 ${remainingCal}` : `超出 ${Math.abs(remainingCal)}` }} kcal
				</text>
			</view>
			<view class="legend-area">
				<view class="legend-block">
					<view class="legend-row">
						<view class="legend-dot lg-teal"></view>
						<text class="legend-name">蛋白质</text>
						<text class="legend-val">{{ todayProtein }}<text class="legend-target"> / {{ targetProtein }}g</text></text>
					</view>
					<view class="legend-track">
						<view class="legend-fill lg-teal" :style="{ width: macroPct(todayProtein, targetProtein) }"></view>
					</view>
				</view>
				<view class="legend-block">
					<view class="legend-row">
						<view class="legend-dot lg-orange"></view>
						<text class="legend-name">碳水</text>
						<text class="legend-val">{{ todayCarbs }}<text class="legend-target"> / {{ targetCarbs }}g</text></text>
					</view>
					<view class="legend-track">
						<view class="legend-fill lg-orange" :style="{ width: macroPct(todayCarbs, targetCarbs) }"></view>
					</view>
				</view>
				<view class="legend-block">
					<view class="legend-row">
						<view class="legend-dot lg-yellow"></view>
						<text class="legend-name">脂肪</text>
						<text class="legend-val">{{ todayFat }}<text class="legend-target"> / {{ targetFat }}g</text></text>
					</view>
					<view class="legend-track">
						<view class="legend-fill lg-yellow" :style="{ width: macroPct(todayFat, targetFat) }"></view>
					</view>
				</view>
			</view>
		</view>

		<!-- 无方案时显示纯数字 + 引导 -->
		<view class="today-card today-simple" v-else>
			<view class="simple-stats">
				<view class="simple-main">
					<text class="simple-val">{{ todayCal }}</text>
					<text class="simple-unit">千卡</text>
				</view>
				<text class="simple-label">{{ isTodaySelected ? '今日已摄入' : selectedDateLabel + '已摄入' }}</text>
				<view class="simple-macros">
					<text class="simple-macro">蛋白{{ todayProtein }}g</text>
					<text class="simple-sep">·</text>
					<text class="simple-macro">碳水{{ todayCarbs }}g</text>
					<text class="simple-sep">·</text>
					<text class="simple-macro">脂肪{{ todayFat }}g</text>
				</view>
			</view>
			<view class="plan-hint" @tap="goToPlan">
				<text class="plan-hint-text">设置饮食目标后可查看进度</text>
				<text class="plan-hint-link">去设置 ›</text>
			</view>
		</view>

		<!-- 今日缺口智能补餐推荐（有饮食方案且存在热量/营养缺口时展示） -->
		<view class="filler-card" v-if="hasPlan && macroFillers.length > 0">
			<view class="filler-head">
				<view class="filler-head-left">
					<AppleIcon name="sparkles" color="#0062CE" :size="26" />
					<text class="filler-title">{{ isTodaySelected ? '今日' : selectedDateLabel }}缺口智能补餐</text>
				</view>
				<text class="filler-sub tabular-nums">差蛋白 {{ Math.max(0, Math.round(targetProtein - (parseFloat(todayProtein) || 0))) }}g · 余 {{ remainingCal }} kcal</text>
			</view>
			<view class="filler-list">
				<view v-for="rec in macroFillers" :key="rec.id" class="filler-row">
					<view class="filler-info">
						<view class="filler-top-line">
							<text class="filler-name">{{ rec.title }}</text>
							<text class="filler-tag">{{ rec.tag }}</text>
						</view>
						<text class="filler-macros tabular-nums">{{ rec.calories }} kcal · 蛋白 {{ rec.protein }}g · 碳水 {{ rec.carbs }}g · 脂肪 {{ rec.fat }}g</text>
					</view>
					<view
						class="filler-btn"
						:class="{ loading: loggingFillerId === rec.id }"
						@tap="quickLogFiller(rec)"
					>
						<text>{{ loggingFillerId === rec.id ? '记录中' : '+ 记加餐' }}</text>
					</view>
				</view>
			</view>
		</view>

		<!-- 饮水打卡卡片（支持撤销上次） -->
		<view class="water-card">
			<view class="water-top">
				<view class="water-left">
					<view class="water-icon-badge">
						<AppleIcon name="droplet" color="#ffffff" :size="28" />
					</view>
					<view>
						<text class="water-title">{{ isTodaySelected ? '今日饮水' : selectedDateLabel + '饮水' }}</text>
						<text class="water-val tabular-nums">{{ waterTotal }} / {{ waterGoal }} ml</text>
					</view>
				</view>
				<view class="water-btns">
					<text v-if="waterRecords.length > 0" class="water-undo" @tap="undoLastWater">撤销</text>
					<text class="water-pill" @tap="logWater(250)">+250ml</text>
					<text class="water-pill" @tap="logWater(500)">+500ml</text>
				</view>
			</view>
			<view class="water-track">
				<view class="water-fill" :style="{ width: macroPct(waterTotal, waterGoal) }"></view>
			</view>
		</view>

		<!-- 一键复刻昨日全部餐次（当日为空且前一天有记录时显示，2秒闭合全天饮食） -->
		<view v-if="todayRecords.length === 0 && prevDayRecords.length > 0" class="copy-prev-card">
			<view class="cpc-left">
				<text class="cpc-title">一键复刻前一天饮食</text>
				<text class="cpc-sub tabular-nums">前一天共 {{ prevDayRecords.length }} 条记录 · {{ prevDayCalories }} kcal</text>
			</view>
			<view class="cpc-btn" :class="{ loading: copyingPrevDay }" @tap="copyPrevDayMeals">
				<text>{{ copyingPrevDay ? '复制中...' : '一键复制' }}</text>
			</view>
		</view>

		<!-- 按餐次分区 -->
		<view class="meal-card" v-for="meal in mealSections" :key="meal.type">
			<view class="meal-header">
				<view class="meal-left">
					<view class="meal-dot" :class="'dot-' + meal.type"></view>
					<text class="meal-name">{{ meal.name }}</text>
				</view>
				<view class="meal-right">
					<text class="meal-cal" v-if="getMealCal(meal.type) > 0">{{ getMealCal(meal.type) }} kcal</text>
					<view class="meal-add" @tap="addDiet(meal.type)"><text>+</text></view>
				</view>
			</view>
			<!-- 该餐进度条 -->
			<view class="meal-progress" v-if="getMealCal(meal.type) > 0">
				<view class="meal-progress-fill" :class="'fill-' + meal.type"
					:style="{ width: macroPct(getMealCal(meal.type), targetCal) }"></view>
			</view>
			<!-- 该餐记录 -->
			<view v-if="getMealRecords(meal.type).length > 0" class="meal-items">
				<view v-for="r in getMealRecords(meal.type)" :key="r.id" class="meal-item" @tap="goToDetail(getRecordDate(r))">
					<text class="mi-cal">{{ r.total_calories }} kcal</text>
					<text class="mi-macro">蛋白{{ r.protein }}g · 碳水{{ r.carbs }}g · 脂肪{{ r.fat }}g</text>
				</view>
			</view>
		</view>

		<!-- 历史记录 — 默认折叠 -->
		<view class="history-section" v-if="historyDays.length > 0">
			<view class="history-toggle" @tap="showHistory = !showHistory">
				<text class="history-title">历史记录</text>
				<text class="history-arrow">{{ showHistory ? '收起' : '展开 ' + historyDays.length + ' 天' }}</text>
			</view>
			<view v-if="showHistory">
				<view v-for="(day, i) in historyDays" :key="i" class="history-card" @tap="goToDetail(day.date)">
				<view class="history-top">
					<view class="history-left">
						<text class="history-date">{{ day.label }}</text>
						<text class="history-sub">{{ day.mealCount }} 餐</text>
					</view>
					<view class="history-right">
						<text class="history-cal">{{ day.totalCal }} kcal</text>
						<text class="history-arrow">›</text>
					</view>
				</view>
				<view class="history-macros">
					<text class="hm-item">蛋白{{ day.protein }}g</text>
					<text class="hm-sep">·</text>
					<text class="hm-item">碳水{{ day.carbs }}g</text>
					<text class="hm-sep">·</text>
					<text class="hm-item">脂肪{{ day.fat }}g</text>
				</view>
				</view>
			</view>
		</view>

		<view v-if="dietList.length === 0 && !loading" class="empty">
			<view class="empty-icon"><AppleIcon name="utensils" color="#8E8E93" :size="48" /></view>
			<text class="empty-title">暂无饮食记录</text>
			<text class="empty-desc">点击每餐旁的 + 开始记录</text>
		</view>
	</view>
</template>

<script>
	import { getDietRecords, createDietRecord } from '../../api/diet'
	import { getDailyWater, addWaterRecord, deleteWaterRecord } from '../../api/water'
	import { getProfile } from '../../api/user'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { getTodayTargets, getCarbCycleDayType, recommendMacroFillers } from '../../utils/dietPlanCalc'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'
	import AppleIcon from '../../components/AppleIcon.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'

	function toLocalDateKey(input = new Date()) {
		const d = input instanceof Date ? input : new Date(input)
		if (Number.isNaN(d.getTime())) return ''
		return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
	}

	export default {
		components: { AppleIcon, TopSafeHeader },
		data() {
			const today = toLocalDateKey()
			return {
				dietList: [], page: 1, pageSize: 50, total: 0, loading: false,
				showHistory: false,
				loggingFillerId: '',
				copyingPrevDay: false,
				todayKey: today,
				selectedDate: today,
				workoutSchedule: '',
				carbOverride: null,
				waterTotal: 0, waterGoal: 2000, waterRecords: [],
				mealSections: [
					{ type: 'breakfast', name: '早餐' },
					{ type: 'lunch', name: '午餐' },
					{ type: 'dinner', name: '晚餐' },
					{ type: 'snack', name: '加餐' }
				]
			}
		},
		computed: {
			isTodaySelected() {
				return this.selectedDate === this.todayKey
			},
			selectedDateLabel() {
				if (this.selectedDate === this.todayKey) return '今天'
				const d = new Date(this.selectedDate + 'T00:00:00')
				const yesterday = new Date()
				yesterday.setDate(yesterday.getDate() - 1)
				if (this.selectedDate === toLocalDateKey(yesterday)) return '昨天'
				return `${d.getMonth() + 1}月${d.getDate()}日`
			},
			todayRecords() {
				return this.dietList.filter(r => this.getRecordDate(r) === this.selectedDate)
			},
			prevDateKey() {
				const d = new Date(this.selectedDate + 'T00:00:00')
				d.setDate(d.getDate() - 1)
				return toLocalDateKey(d)
			},
			prevDayRecords() {
				return this.dietList.filter(r => this.getRecordDate(r) === this.prevDateKey)
			},
			prevDayCalories() {
				return Math.round(this.prevDayRecords.reduce((s, r) => s + (Number(r.total_calories) || 0), 0))
			},
			todayCal() { return this.todayRecords.reduce((s, r) => s + (r.total_calories || 0), 0).toFixed(0) },
			todayProtein() { return this.todayRecords.reduce((s, r) => s + (r.protein || 0), 0).toFixed(0) },
			todayCarbs() { return this.todayRecords.reduce((s, r) => s + (r.carbs || 0), 0).toFixed(0) },
			todayFat() { return this.todayRecords.reduce((s, r) => s + (r.fat || 0), 0).toFixed(0) },
			// 从饮食规划获取所选日期的目标
			hasPlan() {
				const store = useDietPlanStore()
				store.init()
				return !!store.activePlan
			},
			planTargets() {
				const store = useDietPlanStore()
				if (store.activePlan) {
					return getTodayTargets(store.activePlan, new Date(this.selectedDate + 'T12:00:00'), {
						workoutSchedule: this.workoutSchedule,
						overrideType: this.carbOverride
					})
				}
				return null
			},
			carbCycleInfo() {
				const store = useDietPlanStore()
				if (!store.activePlan || store.activePlan.type !== 'carb_cycle') return null
				return getCarbCycleDayType(store.activePlan, new Date(this.selectedDate + 'T12:00:00'), {
					workoutSchedule: this.workoutSchedule,
					overrideType: this.carbOverride
				})
			},
			targetCal() { return this.planTargets?.calories || 2000 },
			remainingCal() { return Math.round(this.targetCal - (parseFloat(this.todayCal) || 0)) },
			targetProtein() { return this.planTargets?.protein || 120 },
			targetCarbs() { return this.planTargets?.carbs || 250 },
			targetFat() { return this.planTargets?.fat || 65 },
			macroFillers() {
				if (!this.hasPlan) return []
				return recommendMacroFillers({
					remainingCalories: this.remainingCal,
					remainingProtein: Math.round(this.targetProtein - (parseFloat(this.todayProtein) || 0)),
					remainingCarbs: Math.round(this.targetCarbs - (parseFloat(this.todayCarbs) || 0))
				})
			},
			pieStyle() {
				const p = parseFloat(this.todayProtein) * 4 || 0
				const c = parseFloat(this.todayCarbs) * 4 || 0
				const f = parseFloat(this.todayFat) * 9 || 0
				const total = p + c + f
				if (total === 0) return 'background: var(--fill-2)'
				const pPct = (p / total) * 360
				const cPct = (c / total) * 360
				return `background: conic-gradient(#00A8C8 0deg ${pPct}deg, #FF9500 ${pPct}deg ${pPct + cPct}deg, #FFCC00 ${pPct + cPct}deg 360deg)`
			},
			historyDays() {
				const map = {}
				this.dietList.forEach(r => {
					const key = this.getRecordDate(r)
					if (!key || key === this.selectedDate) return
					if (!map[key]) map[key] = { date: key, records: [] }
					map[key].records.push(r)
				})
				return Object.values(map).sort((a, b) => b.date.localeCompare(a.date)).slice(0, 10).map(day => {
					const d = new Date(day.date + 'T00:00:00')
					const yesterday = new Date(); yesterday.setDate(yesterday.getDate() - 1)
					const label = d.toDateString() === yesterday.toDateString() ? '昨天' : (d.getMonth()+1) + '月' + d.getDate() + '日'
					return {
						...day, label,
						totalCal: day.records.reduce((s, r) => s + (r.total_calories || 0), 0).toFixed(0),
						protein: day.records.reduce((s, r) => s + (r.protein || 0), 0).toFixed(0),
						carbs: day.records.reduce((s, r) => s + (r.carbs || 0), 0).toFixed(0),
						fat: day.records.reduce((s, r) => s + (r.fat || 0), 0).toFixed(0),
						mealCount: new Set(day.records.map(r => r.meal_type)).size
					}
				})
			}
		},
		onShow() { this.refresh() },
		onPullDownRefresh() { this.refresh().then(() => uni.stopPullDownRefresh()) },
		onReachBottom() { this.loadMore() },
		onShareAppMessage() { return getShareAppMessage('diet') },
		onShareTimeline() { return getShareTimeline('diet') },
		methods: {
			getMealRecords(type) { return this.todayRecords.filter(r => r.meal_type === type) },
			getMealCal(type) { return this.getMealRecords(type).reduce((s, r) => s + (r.total_calories || 0), 0).toFixed(0) },
			getRecordDate(r) { return toLocalDateKey(r?.record_date) },
			shiftSelectedDate(delta) {
				if (delta > 0 && this.isTodaySelected) return
				const d = new Date(this.selectedDate + 'T00:00:00')
				d.setDate(d.getDate() + delta)
				const next = toLocalDateKey(d)
				if (next > this.todayKey) return
				this.selectedDate = next
				this.carbOverride = useDietPlanStore().getCarbOverride(this.selectedDate)
				this.loadWater()
			},
			onPickDate(e) {
				const val = e.detail?.value
				if (val && val <= this.todayKey) {
					this.selectedDate = val
					this.carbOverride = useDietPlanStore().getCarbOverride(this.selectedDate)
					this.loadWater()
				}
			},
			macroPct(val, target) {
				if (!target || target <= 0) return '0%'
				return Math.min(Math.round((parseFloat(val) / target) * 100), 100) + '%'
			},
			async refresh() {
				this.todayKey = toLocalDateKey()
				if (this.selectedDate > this.todayKey) this.selectedDate = this.todayKey
				this.carbOverride = useDietPlanStore().getCarbOverride(this.selectedDate)
				this.page = 1
				this.dietList = []
				await Promise.all([this.load(), this.loadWater(), this.loadSchedule()])
			},
			async loadSchedule() {
				if (!checkLoggedIn()) return
				try {
					const res = await getProfile()
					this.workoutSchedule = res?.data?.workout_schedule || ''
				} catch (e) {}
			},
			async copyPrevDayMeals() {
				if (this.copyingPrevDay || this.prevDayRecords.length === 0) return
				if (!checkLoggedIn()) { requireLogin(); return }
				this.copyingPrevDay = true
				try {
					const targetIso = `${this.selectedDate}T12:00:00.000Z`
					let ok = 0
					for (const rec of this.prevDayRecords) {
						await createDietRecord({
							record_date: targetIso,
							meal_type: rec.meal_type || 'lunch',
							food_items: rec.food_items || '[]',
							total_calories: Number(rec.total_calories) || 0,
							protein: Number(rec.protein) || 0,
							carbs: Number(rec.carbs) || 0,
							fat: Number(rec.fat) || 0,
							notes: rec.notes || ''
						})
						ok++
					}
					uni.showToast({ title: `已复制 ${ok} 条饮食记录`, icon: 'success' })
					await this.refresh()
				} catch (e) {
					uni.showToast({ title: '复制失败，请稍后重试', icon: 'none' })
				} finally {
					this.copyingPrevDay = false
				}
			},
			async loadWater() {
				if (!checkLoggedIn()) { this.waterTotal = 0; this.waterRecords = []; return }
				try {
					const res = await getDailyWater(this.selectedDate)
					if (res?.data) {
						this.waterTotal = res.data.total_ml || 0
						this.waterGoal = res.data.goal_ml || 2000
						this.waterRecords = res.data.records || []
					}
				} catch (e) {}
			},
			async logWater(ml) {
				if (!checkLoggedIn()) { requireLogin(); return }
				try {
					const res = await addWaterRecord({ amount_ml: ml, record_date: this.selectedDate })
					if (res?.data) {
						this.waterTotal = res.data.total_ml || (this.waterTotal + ml)
						this.waterRecords = res.data.records || this.waterRecords
					}
					uni.showToast({ title: `+${ml}ml 已打卡`, icon: 'success' })
				} catch (e) {}
			},
			async undoLastWater() {
				if (!checkLoggedIn() || !this.waterRecords.length) return
				const last = this.waterRecords[this.waterRecords.length - 1]
				if (!last?.id) return
				try {
					await deleteWaterRecord(last.id)
					await this.loadWater()
					uni.showToast({ title: `已撤销 ${last.amount_ml}ml`, icon: 'none' })
				} catch (e) {}
			},
			async loadMore() {
				if (this.loading || this.dietList.length >= this.total) return
				this.page++; await this.load()
			},
			async load() {
				if (this.loading) return
				if (!checkLoggedIn()) { this.loading = false; return }
				this.loading = true
				try {
					const res = await getDietRecords({ page: this.page, page_size: this.pageSize })
					const list = res.data || []
					if (this.page === 1) this.dietList = list
					else this.dietList = [...this.dietList, ...list]
					this.total = res.total || 0
				} catch (e) {}
				this.loading = false
			},
			addDiet(mealType) {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: `/pages/diet/add?meal=${mealType || ''}&date=${this.selectedDate}` })
			},
			async quickLogFiller(rec) {
				if (!rec || this.loggingFillerId) return
				if (!checkLoggedIn()) { requireLogin(); return }
				this.loggingFillerId = rec.id
				try {
					const isoDate = this.isTodaySelected
						? new Date().toISOString()
						: new Date(`${this.selectedDate}T12:00:00`).toISOString()
					await createDietRecord({
						record_date: isoDate,
						meal_type: 'snack',
						food_items: JSON.stringify(rec.items || []),
						total_calories: rec.calories,
						protein: rec.protein,
						carbs: rec.carbs,
						fat: rec.fat,
						notes: '智能补餐推荐'
					})
					uni.showToast({ title: '已一键记入加餐', icon: 'success' })
					this.page = 1
					await this.load()
				} catch (e) {} finally {
					this.loggingFillerId = ''
				}
			},
			goToPlan() { uni.navigateTo({ url: '/pages/diet/plan' }) },
			goToDetail(date) {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/diet/detail?date=' + date })
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page { padding: 0 $spacing-lg; padding-bottom: calc(220rpx + env(safe-area-inset-bottom)); min-height: 100vh; background: $color-bg; }

.header-action-pill {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 8rpx 20rpx;
	min-height: 56rpx;
	background: var(--accent-tint);
	border-radius: $radius-full;
	cursor: pointer;
	@include press-effect;
}
.header-action { font-size: $font-caption1; color: var(--accent-text); font-weight: 600; }

// ========== Date Switcher ==========
.date-switcher {
	@include card;
	padding: 14rpx $spacing-md;
	margin-bottom: $spacing-md;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.ds-btn {
	font-size: $font-footnote;
	color: var(--accent-text);
	font-weight: 600;
	padding: 8rpx 12rpx;

	&.disabled {
		color: $color-label-quaternary;
		opacity: 0.45;
	}
}

.ds-center {
	display: inline-flex;
	align-items: center;
	gap: 8rpx;
	padding: 8rpx 20rpx;
	border-radius: $radius-full;
	background: $color-fill;
}

.ds-label {
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label;
}

.water-undo {
	padding: 10rpx 16rpx;
	border-radius: $radius-full;
	background: $color-fill;
	color: $color-label-secondary;
	font-size: 22rpx;
	font-weight: 600;
}

// ========== Today Card ==========
.today-card {
	@include card;
	padding: $spacing-xl;
	margin-bottom: $spacing-lg;
	display: flex;
	align-items: center;
	gap: $spacing-xl;
}

// Pie chart
.pie-area {
	flex-shrink: 0;
	text-align: center;

	.pie-sub {
		display: block;
		font-size: $font-caption2;
		color: $color-primary;
		font-weight: 600;
		margin-top: $spacing-sm;
		font-variant-numeric: tabular-nums;
		&.over { color: $color-red; }
	}
}

.legend-block {
	display: flex;
	flex-direction: column;
	gap: 8rpx;
}

.legend-track {
	height: 8rpx;
	background: $color-fill;
	border-radius: 999rpx;
	overflow: hidden;
}

.legend-fill {
	height: 100%;
	border-radius: 999rpx;
	transition: width 0.35s ease;
}

.pie-chart {
	width: 160rpx;
	height: 160rpx;
	border-radius: 50%;
	position: relative;
	display: flex;
	align-items: center;
	justify-content: center;

	.pie-center {
		width: 100rpx;
		height: 100rpx;
		border-radius: 50%;
		background: $color-bg-elevated;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		position: relative;
		z-index: 1;

		.pie-val {
			font-size: 32rpx;
			font-weight: 700;
			color: $color-label;
			font-variant-numeric: tabular-nums;
			line-height: 1.1;
		}
		.pie-unit {
			font-size: $font-caption2;
			color: $color-label-quaternary;
		}
	}
}

// Legend
.legend-area {
	flex: 1;
	display: flex;
	flex-direction: column;
	gap: $spacing-md;
}

.legend-row {
	display: flex;
	align-items: center;
	gap: $spacing-sm;

	.legend-dot {
		width: 16rpx;
		height: 16rpx;
		border-radius: 4rpx;
		flex-shrink: 0;
	}
	.lg-teal { background: $color-teal; }
	.lg-orange { background: $color-orange; }
	.lg-yellow { background: $color-yellow; }

	.legend-name {
		font-size: $font-subhead;
		color: $color-label;
		font-weight: 500;
		width: 90rpx;
		flex-shrink: 0;
	}
	.legend-val {
		font-size: $font-subhead;
		color: $color-label;
		font-weight: 700;
		font-variant-numeric: tabular-nums;

		.legend-target {
			font-weight: 400;
			color: $color-label-quaternary;
			font-size: $font-caption1;
		}
	}
}

// Simple mode (no plan)
.today-simple {
	flex-direction: column;
	gap: $spacing-lg;
	text-align: center;

	.simple-stats {
		.simple-main {
			display: flex;
			align-items: baseline;
			justify-content: center;
			gap: $spacing-xs;
		}
		.simple-val {
			font-size: 64rpx;
			font-weight: 700;
			color: $color-label;
			font-variant-numeric: tabular-nums;
			letter-spacing: -2rpx;
		}
		.simple-unit {
			font-size: $font-subhead;
			color: $color-label-quaternary;
		}
		.simple-label {
			display: block;
			font-size: $font-caption1;
			color: $color-label-quaternary;
			margin-top: $spacing-xs;
		}
		.simple-macros {
			display: flex;
			justify-content: center;
			align-items: center;
			gap: $spacing-xs;
			margin-top: $spacing-sm;
		}
		.simple-macro { font-size: $font-caption1; color: $color-label-tertiary; font-weight: 500; }
		.simple-sep { font-size: $font-caption1; color: $color-separator-opaque; }
	}

	.plan-hint {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: $spacing-sm;
		padding: $spacing-md;
		background: $color-fill;
		border-radius: $radius-md;
		@include press-effect;

		.plan-hint-text { font-size: $font-caption1; color: $color-label-quaternary; }
		.plan-hint-link { font-size: $font-caption1; color: $color-primary; font-weight: 600; }
	}
}

// ========== Water Card ==========
.water-card {
	@include card;
	padding: $spacing-lg $spacing-xl;
	margin-bottom: $spacing-md;
}

.water-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;
}

.water-left {
	display: flex;
	align-items: center;
	gap: $spacing-md;
}

.water-icon-badge {
	width: 56rpx;
	height: 56rpx;
	border-radius: $radius-sm;
	background: $color-teal;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.water-title {
	display: block;
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.water-val {
	display: block;
	font-size: $font-caption1;
	color: $color-label-tertiary;
	margin-top: 2rpx;
}

.water-btns {
	display: flex;
	align-items: center;
	gap: $spacing-xs;
}

.water-pill {
	font-size: $font-caption1;
	font-weight: 600;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 10rpx 18rpx;
	border-radius: $radius-full;
	font-variant-numeric: tabular-nums;
	@include press-effect;
}

.water-track {
	height: 10rpx;
	background: $color-fill;
	border-radius: 5rpx;
	overflow: hidden;
}

.water-fill {
	height: 100%;
	background: $color-teal;
	border-radius: 5rpx;
	transition: width 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}

// ========== Meal Cards ==========
.meal-card {
	@include card;
	padding: $spacing-lg $spacing-xl;
	margin-bottom: $spacing-sm;
}

.meal-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
}

.meal-left {
	display: flex;
	align-items: center;
	gap: $spacing-sm;
}

.meal-dot {
	width: 16rpx;
	height: 16rpx;
	border-radius: 50%;
}
.dot-breakfast { background: $color-orange; }
.dot-lunch { background: $color-green; }
.dot-dinner { background: $color-teal; }
.dot-snack { background: $color-pink; }

.meal-name {
	font-size: $font-headline;
	font-weight: 600;
	color: $color-label;
}

.meal-right {
	display: flex;
	align-items: center;
	gap: $spacing-sm;
}

.meal-cal {
	font-size: $font-footnote;
	color: $color-label-quaternary;
	font-weight: 600;
	font-variant-numeric: tabular-nums;
}

.meal-add {
	width: 52rpx;
	height: 52rpx;
	border-radius: 50%;
	background: $color-fill;
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;

	text { font-size: 32rpx; color: $color-primary; font-weight: 400; line-height: 1; }
}

// Meal progress bar
.meal-progress {
	height: 8rpx;
	background: $color-fill;
	border-radius: 4rpx;
	margin-top: $spacing-sm;
	overflow: hidden;

	.meal-progress-fill {
		height: 100%;
		border-radius: 4rpx;
		min-width: 4rpx;
		transition: width 0.5s cubic-bezier(0.16, 1, 0.3, 1);
	}
	.fill-breakfast { background: $color-orange; }
	.fill-lunch { background: $color-green; }
	.fill-dinner { background: $color-teal; }
	.fill-snack { background: $color-pink; }
}

.meal-items {
	margin-top: $spacing-md;
	padding-top: $spacing-md;
	border-top: 0.5rpx solid $color-separator;
}

.meal-item {
	padding: $spacing-xs 0;
	@include press-effect;

	.mi-cal {
		display: block;
		font-size: $font-subhead;
		font-weight: 600;
		color: $color-label;
		font-variant-numeric: tabular-nums;
	}
	.mi-macro {
		display: block;
		font-size: $font-caption2;
		color: $color-label-quaternary;
		margin-top: 2rpx;
	}
}

// ========== History ==========
.history-section { margin-top: $spacing-lg; }

.history-title {
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label-quaternary;
	text-transform: uppercase;
	letter-spacing: 2rpx;
}

.history-toggle {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;
	@include press-effect;

	.history-arrow {
		font-size: $font-caption1;
		color: $color-primary;
		font-weight: 500;
	}
}

.history-card {
	@include card;
	padding: $spacing-lg $spacing-xl;
	margin-bottom: $spacing-xs;
	@include press-effect;

	.history-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	.history-left {
		.history-date { display: block; font-size: $font-body; font-weight: 500; color: $color-label; }
		.history-sub { display: block; font-size: $font-caption2; color: $color-label-quaternary; margin-top: 2rpx; }
	}
	.history-right {
		display: flex; align-items: center; gap: $spacing-xs;
		.history-cal { font-size: $font-subhead; font-weight: 600; color: $color-accent; font-variant-numeric: tabular-nums; }
		.history-arrow { font-size: 32rpx; color: $color-separator-opaque; font-weight: 300; }
	}
	.history-macros {
		display: flex;
		align-items: center;
		gap: $spacing-xs;
		margin-top: $spacing-sm;
		padding-top: $spacing-sm;
		border-top: 0.5rpx solid $color-separator;

		.hm-item { font-size: $font-caption2; color: $color-label-quaternary; font-weight: 500; }
		.hm-sep { font-size: $font-caption2; color: $color-separator-opaque; }
	}
}

.empty {
	@include empty-state;
	.empty-icon-letter { font-size: 44rpx; font-weight: 700; color: $color-label-quaternary; }
}

// ========== Smart Macro Fillers Card ==========
.filler-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-md;
}

.filler-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: $spacing-sm;
}

.filler-head-left {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.filler-title {
	font-size: $font-subhead;
	font-weight: 700;
	color: $color-label;
}

.filler-sub {
	font-size: 20rpx;
	font-weight: 600;
	color: var(--accent-text);
}

.filler-list {
	display: flex;
	flex-direction: column;
	gap: 12rpx;
}

.filler-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 14rpx;
	padding: 14rpx 16rpx;
	border-radius: $radius-md;
	background: $color-bg-grouped;
}

.filler-info {
	flex: 1;
	min-width: 0;
}

.filler-top-line {
	display: flex;
	align-items: center;
	gap: 10rpx;
	flex-wrap: wrap;
}

.filler-name {
	font-size: $font-footnote;
	font-weight: 700;
	color: $color-label;
}

.filler-tag {
	font-size: 18rpx;
	font-weight: 700;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 2rpx 10rpx;
	border-radius: 999rpx;
}

.filler-macros {
	display: block;
	font-size: 20rpx;
	color: $color-label-secondary;
	margin-top: 4rpx;
}

.filler-btn {
	flex-shrink: 0;
	padding: 10rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	@include press-effect;
	text {
		font-size: 22rpx;
		font-weight: 700;
		color: #ffffff;
	}
	&.loading {
		opacity: 0.6;
	}
}

.copy-prev-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-md;
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-md;
	background: var(--accent-tint);
	border-color: var(--separator);
}
.cpc-left { flex: 1; }
.cpc-title { display: block; font-size: $font-subhead; font-weight: 700; color: $color-label; }
.cpc-sub { display: block; font-size: 22rpx; color: $color-label-secondary; margin-top: 4rpx; }
.cpc-btn {
	flex-shrink: 0;
	padding: 10rpx 22rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	text { font-size: 24rpx; font-weight: 600; color: #ffffff; }
	&.loading { opacity: 0.6; }
}
</style>
