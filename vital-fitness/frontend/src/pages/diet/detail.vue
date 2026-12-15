<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="nav-bar">
			<text class="nav-back" @tap="goBack">‹ 返回</text>
			<text class="nav-title">{{ dayLabel }}</text>
			<text class="nav-action" @tap="goAdd">+ 添加</text>
		</view>

		<!-- 当天汇总 -->
		<view class="summary-card" v-if="records.length > 0">
			<view class="summary-top">
				<text class="summary-cal">{{ totalCal }}</text>
				<text class="summary-unit">千卡</text>
			</view>
			<view class="summary-macros">
				<view class="macro-col">
					<view class="macro-track"><view class="macro-fill fill-teal" :style="{ width: macroPercent(totalProtein, targetProtein) }"></view></view>
					<text class="macro-label">蛋白 {{ totalProtein }}/{{ targetProtein }}g</text>
				</view>
				<view class="macro-col">
					<view class="macro-track"><view class="macro-fill fill-orange" :style="{ width: macroPercent(totalCarbs, targetCarbs) }"></view></view>
					<text class="macro-label">碳水 {{ totalCarbs }}/{{ targetCarbs }}g</text>
				</view>
				<view class="macro-col">
					<view class="macro-track"><view class="macro-fill fill-yellow" :style="{ width: macroPercent(totalFat, targetFat) }"></view></view>
					<text class="macro-label">脂肪 {{ totalFat }}/{{ targetFat }}g</text>
				</view>
			</view>
		</view>

		<!-- 按餐次分组 -->
		<view v-for="meal in mealOrder" :key="meal.type">
			<view v-if="getMealRecords(meal.type).length > 0" class="meal-group">
				<view class="meal-group-header">
					<view class="meal-group-left">
						<view class="meal-dot" :class="'dot-' + meal.type"></view>
						<text class="meal-group-title">{{ meal.name }}</text>
					</view>
					<text class="meal-group-cal">{{ getMealCal(meal.type) }} kcal</text>
				</view>

				<view v-for="r in getMealRecords(meal.type)" :key="r.id" class="meal-record">
					<view class="meal-record-info">
						<text class="meal-record-cal">{{ r.total_calories }} kcal</text>
						<text class="meal-record-macro">蛋白{{ r.protein }}g · 碳水{{ r.carbs }}g · 脂肪{{ r.fat }}g</text>
						<view v-if="parseFoodItems(r).length > 0" class="food-items-list">
							<text v-for="(fi, idx) in parseFoodItems(r)" :key="idx" class="food-item-pill">
								{{ fi.name }} {{ fi.grams }}g · {{ fi.calories }}kcal
							</text>
						</view>
						<text v-if="r.notes" class="meal-record-notes">{{ r.notes }}</text>
					</view>
					<view class="meal-record-ops">
						<text class="meal-record-edit" @tap="openEdit(r)">编辑</text>
						<text class="meal-record-delete" @tap="confirmDelete(r)">删除</text>
					</view>
				</view>
			</view>
		</view>

		<view v-if="records.length === 0" class="empty">
			<view class="empty-icon">
				<AppleIcon name="utensils" color="#8E8E93" :size="48" />
			</view>
			<text class="empty-title">当天暂无饮食记录</text>
			<text class="empty-desc">点击右上角添加记录</text>
		</view>

		<!-- 编辑餐次弹窗 -->
		<view v-if="showEdit" class="edit-mask" @tap="showEdit = false"></view>
		<view v-if="showEdit" class="edit-sheet">
			<view class="sheet-handle"></view>
			<text class="sheet-title">编辑餐次记录</text>

			<view class="edit-meal-tabs">
				<text
					v-for="m in mealOrder"
					:key="m.type"
					class="edit-meal-pill"
					:class="{ active: editMealType === m.type }"
					@tap="editMealType = m.type"
				>{{ m.name }}</text>
			</view>

			<scroll-view v-if="editItems.length > 0" scroll-y class="edit-food-scroll">
				<view v-for="(fi, idx) in editItems" :key="idx" class="edit-food-row">
					<view class="ef-left">
						<text class="ef-name">{{ fi.name }}</text>
						<text class="ef-sub tabular-nums">{{ calcEditItemCal(fi) }} kcal · 蛋{{ calcEditItemMacro(fi, 'protein') }}g</text>
					</view>
					<view class="ef-right">
						<input
							type="digit"
							v-model="fi.grams"
							class="ef-grams-input"
							placeholder="100"
						/>
						<text class="ef-unit">g</text>
						<text
							class="ef-del"
							:class="{ disabled: editItems.length <= 1 }"
							@tap="removeEditItem(idx)"
						>✕</text>
					</view>
				</view>
			</scroll-view>

			<view v-if="editItems.length > 0" class="edit-summary-bar tabular-nums">
				<text>合计 {{ editTotalCal }} kcal · 蛋白 {{ editTotalProtein }}g · 碳水 {{ editTotalCarbs }}g · 脂肪 {{ editTotalFat }}g</text>
			</view>

			<view class="edit-note-row">
				<text class="edit-note-label">备注</text>
				<input v-model="editNotes" class="edit-note-input" placeholder="可选" />
			</view>

			<view class="edit-sheet-actions">
				<view class="esa-btn cancel" @tap="showEdit = false"><text>取消</text></view>
				<view class="esa-btn confirm" @tap="saveEdit"><text>{{ savingEdit ? '保存中...' : '保存修改' }}</text></view>
			</view>
		</view>
	</view>
</template>

<script>
	import { getDietRecords, updateDietRecord, deleteDietRecord } from '../../api/diet'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { getTodayTargets } from '../../utils/dietPlanCalc'
	import AppleIcon from '../../components/AppleIcon.vue'

	function toLocalDateKey(input) {
		const d = new Date(input)
		if (Number.isNaN(d.getTime())) return ''
		return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
	}

	export default {
		components: { AppleIcon },
		data() {
			return {
				date: '', records: [],
				mealOrder: [
					{ type: 'breakfast', name: '早餐' },
					{ type: 'lunch', name: '午餐' },
					{ type: 'dinner', name: '晚餐' },
					{ type: 'snack', name: '加餐' }
				],
				showEdit: false,
				savingEdit: false,
				editingId: 0,
				editMealType: 'lunch',
				editItems: [],
				editNotes: ''
			}
		},
		computed: {
			topPadding() {
				const app = getApp()
				return (app.globalData?.customBarHeight || 88) + 8
			},
			dayLabel() {
				if (!this.date) return ''
				const d = new Date(this.date + 'T00:00:00')
				const today = new Date()
				const yesterday = new Date(today)
				yesterday.setDate(yesterday.getDate() - 1)
				if (d.toDateString() === today.toDateString()) return '今天的饮食'
				if (d.toDateString() === yesterday.toDateString()) return '昨天的饮食'
				return (d.getMonth() + 1) + '月' + d.getDate() + '日饮食'
			},
			totalCal() { return this.records.reduce((s, r) => s + (r.total_calories || 0), 0).toFixed(0) },
			totalProtein() { return this.records.reduce((s, r) => s + (r.protein || 0), 0).toFixed(0) },
			totalCarbs() { return this.records.reduce((s, r) => s + (r.carbs || 0), 0).toFixed(0) },
			totalFat() { return this.records.reduce((s, r) => s + (r.fat || 0), 0).toFixed(0) },
			planTargets() {
				const store = useDietPlanStore()
				store.init()
				if (store.activePlan) {
					return getTodayTargets(store.activePlan, this.date ? new Date(this.date + 'T00:00:00') : new Date())
				}
				return { protein: 120, carbs: 250, fat: 65 }
			},
			targetProtein() { return Math.round(this.planTargets.protein || 120) },
			targetCarbs() { return Math.round(this.planTargets.carbs || 250) },
			targetFat() { return Math.round(this.planTargets.fat || 65) },
			editTotalCal() { return Math.round(this.editItems.reduce((s, it) => s + this.calcEditItemCal(it), 0)) },
			editTotalProtein() { return +(this.editItems.reduce((s, it) => s + this.calcEditItemMacro(it, 'protein'), 0)).toFixed(1) },
			editTotalCarbs() { return +(this.editItems.reduce((s, it) => s + this.calcEditItemMacro(it, 'carbs'), 0)).toFixed(1) },
			editTotalFat() { return +(this.editItems.reduce((s, it) => s + this.calcEditItemMacro(it, 'fat'), 0)).toFixed(1) }
		},
		onLoad(opts) { this.date = opts.date || '' },
		onShow() { this.load() },
		methods: {
			goBack() { uni.navigateBack() },
			parseFoodItems(r) {
				if (!r || !r.food_items) return []
				try {
					const arr = JSON.parse(r.food_items)
					return Array.isArray(arr) ? arr : []
				} catch {
					return []
				}
			},
			goAdd() { uni.navigateTo({ url: '/pages/diet/add' + (this.date ? '?date=' + this.date : '') }) },
			getMealRecords(type) { return this.records.filter(r => r.meal_type === type) },
			getMealCal(type) { return this.getMealRecords(type).reduce((s, r) => s + (r.total_calories || 0), 0).toFixed(0) },
			macroPercent(val, target) {
				return Math.min((parseFloat(val) / target) * 100, 100) + '%'
			},
			async load() {
				if (!this.date) return
				try {
					const res = await getDietRecords({ page: 1, page_size: 200 })
					const all = res.data || []
					this.records = all.filter(r => toLocalDateKey(r.record_date) === this.date)
				} catch (e) {}
			},
			openEdit(r) {
				this.editingId = r.id
				this.editMealType = r.meal_type || 'lunch'
				this.editNotes = r.notes || ''
				const items = this.parseFoodItems(r)
				if (items.length > 0) {
					this.editItems = items.map(fi => {
						const g = Math.max(1, Number(fi.grams || 100))
						return {
							name: fi.name || '食物',
							grams: String(g),
							calPer100: (Number(fi.calories || 0) * 100) / g,
							proteinPer100: (Number(fi.protein || 0) * 100) / g,
							carbsPer100: (Number(fi.carbs || 0) * 100) / g,
							fatPer100: (Number(fi.fat || 0) * 100) / g
						}
					})
				} else {
					this.editItems = [{
						name: '整餐汇总',
						grams: '100',
						calPer100: Number(r.total_calories || 0),
						proteinPer100: Number(r.protein || 0),
						carbsPer100: Number(r.carbs || 0),
						fatPer100: Number(r.fat || 0)
					}]
				}
				this.showEdit = true
			},
			calcEditItemCal(fi) {
				const g = parseFloat(fi.grams) || 0
				return Math.round((fi.calPer100 || 0) * g / 100)
			},
			calcEditItemMacro(fi, key) {
				const g = parseFloat(fi.grams) || 0
				return +(((fi[key + 'Per100'] || 0) * g) / 100).toFixed(1)
			},
			removeEditItem(idx) {
				if (this.editItems.length <= 1) return
				this.editItems.splice(idx, 1)
			},
			async saveEdit() {
				const valid = this.editItems.filter(fi => (parseFloat(fi.grams) || 0) > 0)
				if (valid.length === 0) {
					uni.showToast({ title: '请至少保留一项有效份量', icon: 'none' })
					return
				}
				const serialized = valid.map(fi => ({
					name: fi.name,
					grams: parseFloat(fi.grams),
					calories: this.calcEditItemCal(fi),
					protein: this.calcEditItemMacro(fi, 'protein'),
					carbs: this.calcEditItemMacro(fi, 'carbs'),
					fat: this.calcEditItemMacro(fi, 'fat')
				}))
				this.savingEdit = true
				try {
					await updateDietRecord(this.editingId, {
						meal_type: this.editMealType,
						food_items: JSON.stringify(serialized),
						total_calories: serialized.reduce((s, i) => s + i.calories, 0),
						protein: +(serialized.reduce((s, i) => s + i.protein, 0)).toFixed(1),
						carbs: +(serialized.reduce((s, i) => s + i.carbs, 0)).toFixed(1),
						fat: +(serialized.reduce((s, i) => s + i.fat, 0)).toFixed(1),
						notes: this.editNotes.trim()
					})
					uni.showToast({ title: '已更新', icon: 'success' })
					this.showEdit = false
					this.load()
				} catch (e) {} finally {
					this.savingEdit = false
				}
			},
			confirmDelete(r) {
				const name = { breakfast: '早餐', lunch: '午餐', dinner: '晚餐', snack: '加餐' }[r.meal_type] || ''
				uni.showModal({
					title: '确认删除',
					content: `删除这条${name}记录？`,
					success: async (res) => {
						if (res.confirm) {
							try {
								await deleteDietRecord(r.id)
								uni.showToast({ title: '已删除', icon: 'success' })
								this.load()
							} catch (e) {}
						}
					}
				})
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-xl;
	padding-bottom: 40rpx;
	min-height: 100vh;
	background: $color-bg;
}

.nav-bar {
	@include nav-bar;
	.nav-back { font-size: $font-callout; color: $color-primary; font-weight: 500; }
	.nav-title { font-size: $font-headline; font-weight: 600; color: $color-label; }
	.nav-action { font-size: $font-subhead; color: $color-primary; font-weight: 600; }
}

// --- Summary Card ---
.summary-card {
	@include card;
	padding: $spacing-xl;
	margin-bottom: $spacing-lg;

	.summary-top {
		display: flex;
		align-items: baseline;
		margin-bottom: $spacing-lg;

		.summary-cal {
			font-size: 56rpx;
			font-weight: 700;
			color: $color-primary;
			letter-spacing: -2rpx;
			font-variant-numeric: tabular-nums;
		}
		.summary-unit {
			font-size: $font-footnote;
			color: $color-label-quaternary;
			margin-left: $spacing-xs;
		}
	}

	.summary-macros {
		display: flex;
		gap: $spacing-md;
	}
}

.macro-col {
	flex: 1;

	.macro-label {
		display: block;
		font-size: $font-caption2;
		color: $color-label-tertiary;
		font-weight: 500;
		margin-top: $spacing-xs;
		text-align: center;
	}
}

.macro-track {
	height: 12rpx;
	background: $color-fill;
	border-radius: 6rpx;
	overflow: hidden;
}

.macro-fill {
	height: 100%;
	border-radius: 6rpx;
	min-width: 4rpx;
	transition: width 0.4s cubic-bezier(0.16, 1, 0.3, 1);
}
.fill-teal { background: $color-teal; }
.fill-orange { background: $color-orange; }
.fill-yellow { background: $color-yellow; }

// --- Meal Group ---
.meal-group {
	@include card;
	padding: $spacing-lg $spacing-xl;
	margin-bottom: $spacing-sm;
}

.meal-group-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
}

.meal-group-left {
	display: flex;
	align-items: center;
	gap: $spacing-sm;
}

.meal-dot {
	width: 14rpx;
	height: 14rpx;
	border-radius: 50%;
}
.dot-breakfast { background: $color-orange; }
.dot-lunch { background: $color-green; }
.dot-dinner { background: $color-primary; }
.dot-snack { background: $color-pink; }

.meal-group-title {
	font-size: $font-headline;
	font-weight: 600;
	color: $color-label;
}

.meal-group-cal {
	font-size: $font-subhead;
	font-weight: 700;
	color: $color-accent;
	font-variant-numeric: tabular-nums;
}

.meal-record {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: $spacing-md 0;
	border-top: 0.5rpx solid $color-separator;
	margin-top: $spacing-md;

	.meal-record-info {
		flex: 1;

		.meal-record-cal {
			display: block;
			font-size: $font-body;
			font-weight: 600;
			color: $color-label;
			font-variant-numeric: tabular-nums;
		}
		.meal-record-macro {
			display: block;
			font-size: $font-caption2;
			color: $color-label-quaternary;
			margin-top: 4rpx;
		}
		.food-items-list {
			display: flex;
			flex-wrap: wrap;
			gap: 8rpx;
			margin-top: 10rpx;
		}
		.food-item-pill {
			font-size: $font-caption2;
			color: $color-label-secondary;
			background: $color-fill;
			padding: 6rpx 14rpx;
			border-radius: $radius-full;
			font-variant-numeric: tabular-nums;
		}
		.meal-record-notes {
			display: block;
			font-size: $font-caption1;
			color: $color-label-tertiary;
			margin-top: 4rpx;
			line-height: 1.4;
		}
	}

	.meal-record-delete {
		font-size: $font-caption1;
		color: $color-red;
		font-weight: 500;
		padding: $spacing-xs $spacing-sm;
		&:active { opacity: 0.5; }
	}
}

.meal-record-ops {
	display: flex;
	align-items: center;
	gap: 16rpx;
	flex-shrink: 0;
}

.meal-record-edit {
	font-size: $font-footnote;
	color: var(--accent-text);
	font-weight: 600;
}

.edit-mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.45);
	z-index: 998;
}

.edit-sheet {
	position: fixed;
	left: 0;
	right: 0;
	bottom: 0;
	z-index: 999;
	background: $color-bg-elevated;
	border-radius: $radius-xl $radius-xl 0 0;
	padding: $spacing-md $spacing-xl calc(env(safe-area-inset-bottom) + #{$spacing-xl});
	max-width: 720px;
	margin: 0 auto;
}

.sheet-handle {
	width: 72rpx;
	height: 8rpx;
	border-radius: 999rpx;
	background: $color-separator-opaque;
	margin: 0 auto $spacing-md;
}

.sheet-title {
	display: block;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
	margin-bottom: $spacing-md;
}

.edit-meal-tabs {
	display: grid;
	grid-template-columns: repeat(4, 1fr);
	gap: 10rpx;
	margin-bottom: $spacing-md;
}

.edit-meal-pill {
	text-align: center;
	padding: 12rpx 0;
	border-radius: $radius-md;
	background: $color-fill;
	font-size: $font-footnote;
	color: $color-label-secondary;
	font-weight: 600;

	&.active {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.edit-food-scroll {
	max-height: 420rpx;
	margin-bottom: $spacing-sm;
}

.edit-food-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	padding: 14rpx 16rpx;
	background: $color-fill;
	border-radius: $radius-md;
	margin-bottom: 10rpx;
}

.ef-left {
	flex: 1;
	min-width: 0;
}

.ef-name {
	display: block;
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.ef-sub {
	display: block;
	font-size: 22rpx;
	color: $color-label-tertiary;
	margin-top: 2rpx;
}

.ef-right {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.ef-grams-input {
	width: 112rpx;
	height: 60rpx;
	background: $color-bg-elevated;
	border-radius: 12rpx;
	text-align: center;
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.ef-unit {
	font-size: 22rpx;
	color: $color-label-tertiary;
}

.ef-del {
	font-size: 26rpx;
	color: $color-red;
	padding: 4rpx 8rpx;
	&.disabled { opacity: 0.25; }
}

.edit-summary-bar {
	font-size: 22rpx;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 12rpx 16rpx;
	border-radius: $radius-md;
	margin-bottom: $spacing-md;
	font-weight: 600;
}

.edit-note-row {
	display: flex;
	align-items: center;
	gap: 16rpx;
	margin-bottom: $spacing-md;
}

.edit-note-label {
	font-size: $font-footnote;
	color: $color-label-tertiary;
}

.edit-note-input {
	flex: 1;
	height: 68rpx;
	background: $color-fill;
	border-radius: $radius-md;
	padding: 0 18rpx;
	font-size: $font-footnote;
	color: $color-label;
}

.edit-sheet-actions {
	display: flex;
	gap: 14rpx;
}

.esa-btn {
	flex: 1;
	height: 82rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;

	&.cancel { background: $color-fill; color: $color-label-secondary; }
	&.confirm { background: var(--accent-fill); color: #ffffff; }
}

.empty {
	@include empty-state;

	.empty-icon-letter {
		font-size: 44rpx;
		font-weight: 700;
		color: $color-label-quaternary;
	}
}
</style>
