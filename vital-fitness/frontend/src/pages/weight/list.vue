<template>
	<view class="page">
		<TopSafeHeader title="体重与围度" show-back>
			<template #right>
				<text class="header-action" @tap="addWeight">+ 记录</text>
			</template>
		</TopSafeHeader>

		<!-- 目标体重卡片 -->
		<view class="goal-card" @tap="openGoalModal">
			<view class="goal-top">
				<view class="goal-left">
					<view class="goal-icon">
						<AppleIcon name="target" color="#ffffff" :size="28" />
					</view>
					<view>
						<text class="goal-title">目标体重</text>
						<text class="goal-sub" v-if="targetWeight > 0">
							{{ goalStatusText }}
						</text>
						<text class="goal-sub" v-else>点击设置你的目标体重</text>
					</view>
				</view>
				<view class="goal-right">
					<text class="goal-val tabular-nums" v-if="targetWeight > 0">{{ targetWeight }} kg</text>
					<text class="goal-set-link" v-else>去设置 ›</text>
				</view>
			</view>
			<view v-if="targetWeight > 0 && goalEta && goalEta.text" class="goal-eta-strip" :class="goalEta.status">
				<text class="goal-eta-text tabular-nums">{{ goalEta.text }}</text>
			</view>
		</view>

		<!-- 体重目标趋势折线图 -->
		<view v-if="trendPoints.length > 0" class="section-card">
			<view class="section-head">
				<text class="section-title">体重趋势</text>
				<text v-if="targetWeight > 0" class="section-meta tabular-nums">目标线 {{ targetWeight }} kg</text>
			</view>
			<TrendLineChart
				:points="trendPoints"
				color="#34C759"
				unit="kg"
				:height="240"
				:target-value="targetWeight"
				:target-label="targetWeight > 0 ? '目标 ' + targetWeight + ' kg' : ''"
			/>
			<view v-if="weightSummary" class="trend-summary-strip">
				<view class="ts-cell">
					<text class="ts-label">近7日均值</text>
					<text class="ts-val tabular-nums">{{ weightSummary.avg7 }} kg</text>
				</view>
				<view class="ts-divider"></view>
				<view class="ts-cell">
					<text class="ts-label">周均变化</text>
					<text
						class="ts-val tabular-nums"
						:class="weightSummary.weeklyDelta !== null ? (weightSummary.weeklyDelta < 0 ? 'down' : (weightSummary.weeklyDelta > 0 ? 'up' : '')) : ''"
					>{{ weightWeeklyDeltaText }}</text>
				</view>
				<view class="ts-divider"></view>
				<view class="ts-cell">
					<text class="ts-label">近期区间</text>
					<text class="ts-val tabular-nums">{{ weightSummary.minWeight }}–{{ weightSummary.maxWeight }}</text>
				</view>
			</view>
		</view>

		<!-- 最新身体围度快照 -->
		<view v-if="latestMeasurements.length > 0" class="section-card">
			<view class="section-head">
				<text class="section-title">身体围度与体脂</text>
				<text class="section-meta">最近测量快照</text>
			</view>
			<view class="snapshot-grid">
				<view v-for="m in latestMeasurements" :key="m.key" class="snapshot-tile">
					<view class="snapshot-head">
						<view class="snapshot-dot" :style="{ backgroundColor: m.color }"></view>
						<text class="snapshot-name">{{ m.label }}</text>
					</view>
					<view class="snapshot-val-row">
						<text class="snapshot-val tabular-nums">{{ m.value }}</text>
						<text class="snapshot-unit">{{ m.unit }}</text>
					</view>
					<text v-if="m.delta !== null" class="snapshot-delta tabular-nums" :class="m.delta < 0 ? 'down' : (m.delta > 0 ? 'up' : '')">
						{{ m.delta === 0 ? '持平' : (m.delta > 0 ? '+' + m.delta : m.delta) + ' ' + m.unit }}
					</text>
				</view>
			</view>
		</view>

		<view class="list">
			<view v-for="(r, i) in weightList" :key="r.id || i" class="weight-card">
				<view class="weight-row">
					<view class="weight-left">
						<view class="weight-main">
							<text class="weight-val">{{ r.weight }}</text>
							<text class="weight-unit">kg</text>
						</view>
						<text v-if="r.bmi" class="weight-bmi">BMI {{ r.bmi }}</text>
					</view>
					<view class="weight-right">
						<text class="weight-date">{{ formatDate(r.record_date) }}</text>
						<view class="weight-right-bottom">
							<view v-if="i < weightList.length - 1" class="weight-trend">
								<text :class="getTrend(r, weightList[i+1]).cls">{{ getTrend(r, weightList[i+1]).text }}</text>
							</view>
							<text class="weight-edit" @tap.stop="openEditModal(r)">编辑</text>
							<text class="weight-delete" @tap.stop="confirmDelete(r)">删除</text>
						</view>
					</view>
				</view>

				<!-- 围度与体脂标签 -->
				<view v-if="getRecordTags(r).length > 0 || r.note" class="record-extras">
					<view v-if="getRecordTags(r).length > 0" class="extra-tags">
						<text v-for="t in getRecordTags(r)" :key="t.key" class="extra-tag tabular-nums">
							{{ t.text }}
						</text>
					</view>
					<text v-if="r.note" class="extra-note">{{ r.note }}</text>
				</view>
			</view>
		</view>

		<view v-if="weightList.length === 0" class="empty">
			<view class="empty-icon">
				<AppleIcon name="scale" color="#8E8E93" :size="48" />
			</view>
			<text class="empty-title">暂无体重与围度记录</text>
			<text class="empty-desc">定期记录体重、体脂率与围度，清晰追踪形体变化</text>
			<view class="empty-btn" @tap="addWeight">
				<text>开始记录</text>
			</view>
		</view>

		<!-- 编辑体重与围度弹窗 -->
		<view v-if="showEditModal" class="modal-mask" @tap="showEditModal = false">
			<view class="modal-box edit-modal-box" @tap.stop>
				<text class="modal-title">编辑记录 · {{ editRecordDateLabel }}</text>
				<text class="modal-desc">可修改体重、体脂率、各部位围度与备注（留空或填 0 表示未测）</text>
				<scroll-view scroll-y class="edit-fields-scroll">
					<view class="edit-weight-row">
						<text class="ef-label">体重 (kg)</text>
						<input type="digit" v-model="editForm.weight" class="ef-input main" placeholder="例如 68.5" />
					</view>
					<view class="edit-measure-grid">
						<view v-for="f in measurementFields" :key="f.key" class="ef-tile">
							<text class="ef-tile-label">{{ f.label }} ({{ f.unit }})</text>
							<input type="digit" v-model="editForm[f.key]" class="ef-input" :placeholder="f.placeholder" />
						</view>
					</view>
					<view class="edit-note-row">
						<text class="ef-label">备注</text>
						<input type="text" v-model="editForm.note" class="ef-input note" maxlength="100" placeholder="如：晨起空腹" />
					</view>
				</scroll-view>
				<view class="modal-actions">
					<view class="modal-btn cancel" @tap="showEditModal = false"><text>取消</text></view>
					<view class="modal-btn confirm" @tap="saveEditRecord"><text>{{ savingEdit ? '保存中...' : '保存修改' }}</text></view>
				</view>
			</view>
		</view>

		<!-- 设置目标体重弹窗 -->
		<view v-if="showGoalModal" class="modal-mask" @tap="showGoalModal = false">
			<view class="modal-box" @tap.stop>
				<text class="modal-title">设置目标体重</text>
				<text class="modal-desc">输入你的理想体重（kg），趋势图将同步展示目标参考线</text>
				<view class="modal-input-row">
					<input
						type="digit"
						v-model="goalInput"
						class="modal-input"
						placeholder="例如 65.0"
						focus
					/>
					<text class="modal-unit">kg</text>
				</view>
				<view class="modal-actions">
					<view class="modal-btn cancel" @tap="showGoalModal = false"><text>取消</text></view>
					<view class="modal-btn confirm" @tap="saveGoal"><text>{{ savingGoal ? '保存中...' : '保存' }}</text></view>
				</view>
			</view>
		</view>
	</view>
</template>

<script>
	import { getWeights, updateWeight, deleteWeight } from '../../api/weight'
	import { getProfile, updateProfile } from '../../api/user'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'
	import { BODY_MEASUREMENT_FIELDS, extractLatestMeasurements, formatShortDate, computeWeightTrendSummary, estimateWeightGoalETA } from '../../utils/statsChart'
	import AppleIcon from '../../components/AppleIcon.vue'
	import TrendLineChart from '../../components/TrendLineChart.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'

	export default {
		components: { AppleIcon, TrendLineChart, TopSafeHeader },
		data() {
			return {
				weightList: [],
				page: 1,
				pageSize: 20,
				total: 0,
				loading: false,
				targetWeight: 0,
				showGoalModal: false,
				goalInput: '',
				savingGoal: false,
				measurementFields: BODY_MEASUREMENT_FIELDS,
				showEditModal: false,
				savingEdit: false,
				editingRecordId: 0,
				editRecordDateLabel: '',
				editForm: {
					weight: '',
					body_fat: '',
					waist: '',
					chest: '',
					arm: '',
					hip: '',
					thigh: '',
					note: ''
				}
			}
		},
		computed: {
			latestWeight() {
				return this.weightList.length > 0 ? this.weightList[0].weight : 0
			},
			goalStatusText() {
				if (!this.targetWeight) return ''
				if (!this.latestWeight) return `目标 ${this.targetWeight} kg`
				const diff = +(this.latestWeight - this.targetWeight).toFixed(1)
				if (Math.abs(diff) <= 0.2) return '已达成目标体重'
				if (diff > 0) return `距离目标还差 -${diff} kg`
				return `距离目标还差 +${Math.abs(diff)} kg`
			},
			trendPoints() {
				return [...this.weightList]
					.slice(0, 20)
					.reverse()
					.map(r => ({
						label: formatShortDate(r.record_date),
						value: Number(r.weight)
					}))
			},
			latestMeasurements() {
				return extractLatestMeasurements(this.weightList)
			},
			weightSummary() {
				return computeWeightTrendSummary(this.weightList)
			},
			goalEta() {
				if (!this.targetWeight || !this.latestWeight) return null
				return estimateWeightGoalETA({
					currentWeight: this.weightSummary?.avg7 || this.latestWeight,
					targetWeight: this.targetWeight,
					weeklyDelta: this.weightSummary?.weeklyDelta ?? null
				})
			},
			weightWeeklyDeltaText() {
				const s = this.weightSummary
				if (!s || s.weeklyDelta === null) return '数据积累中'
				if (s.weeklyDelta === 0) return '持平'
				return `${s.weeklyDelta > 0 ? '+' : ''}${s.weeklyDelta} kg/周`
			}
		},
		onShow() { this.refresh() },
		onPullDownRefresh() { this.refresh().then(() => uni.stopPullDownRefresh()) },
		onReachBottom() { this.loadMore() },
		onShareAppMessage() { return getShareAppMessage('weight') },
		onShareTimeline() { return getShareTimeline('weight') },
		methods: {
			async refresh() {
				this.page = 1
				this.weightList = []
				await Promise.all([this.load(), this.loadGoal()])
			},
			async loadGoal() {
				if (!checkLoggedIn()) return
				try {
					const res = await getProfile()
					if (res?.data?.target_weight) {
						this.targetWeight = res.data.target_weight
					}
				} catch (e) {}
			},
			openGoalModal() {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.goalInput = this.targetWeight > 0 ? String(this.targetWeight) : ''
				this.showGoalModal = true
			},
			async saveGoal() {
				const val = parseFloat(this.goalInput)
				if (!val || val < 20 || val > 300) {
					uni.showToast({ title: '请输入合理的体重 (20-300kg)', icon: 'none' })
					return
				}
				this.savingGoal = true
				try {
					await updateProfile({ target_weight: val })
					this.targetWeight = val
					this.showGoalModal = false
					uni.showToast({ title: '目标已更新', icon: 'success' })
				} catch (e) {} finally {
					this.savingGoal = false
				}
			},
			async loadMore() {
				if (this.loading || this.weightList.length >= this.total) return
				this.page++
				await this.load()
			},
			async load() {
				if (this.loading) return
				if (!checkLoggedIn()) { this.loading = false; return }
				this.loading = true
				try {
					const res = await getWeights({ page: this.page, page_size: this.pageSize })
					const list = res.data || []
					if (this.page === 1) {
						this.weightList = list
					} else {
						this.weightList = [...this.weightList, ...list]
					}
					this.total = res.total || 0
				} catch (e) {}
				this.loading = false
			},
			getRecordTags(r) {
				const tags = []
				for (const f of BODY_MEASUREMENT_FIELDS) {
					const val = Number(r?.[f.key] || 0)
					if (val > 0) {
						tags.push({ key: f.key, text: `${f.label} ${val}${f.unit}` })
					}
				}
				return tags
			},
			openEditModal(r) {
				this.editingRecordId = r.id
				this.editRecordDateLabel = this.formatDate(r.record_date)
				this.editForm = {
					weight: r.weight ? String(r.weight) : '',
					body_fat: r.body_fat ? String(r.body_fat) : '',
					waist: r.waist ? String(r.waist) : '',
					chest: r.chest ? String(r.chest) : '',
					arm: r.arm ? String(r.arm) : '',
					hip: r.hip ? String(r.hip) : '',
					thigh: r.thigh ? String(r.thigh) : '',
					note: r.note || ''
				}
				this.showEditModal = true
			},
			async saveEditRecord() {
				const w = parseFloat(this.editForm.weight)
				if (!w || w < 20 || w > 300) {
					uni.showToast({ title: '请输入有效的体重 (20-300 kg)', icon: 'none' })
					return
				}
				this.savingEdit = true
				try {
					await updateWeight(this.editingRecordId, {
						weight: w,
						body_fat: parseFloat(this.editForm.body_fat) || 0,
						waist: parseFloat(this.editForm.waist) || 0,
						chest: parseFloat(this.editForm.chest) || 0,
						arm: parseFloat(this.editForm.arm) || 0,
						hip: parseFloat(this.editForm.hip) || 0,
						thigh: parseFloat(this.editForm.thigh) || 0,
						note: (this.editForm.note || '').trim()
					})
					this.showEditModal = false
					uni.showToast({ title: '已更新记录', icon: 'success' })
					this.refresh()
				} catch (e) {} finally {
					this.savingEdit = false
				}
			},
			confirmDelete(r) {
				uni.showModal({
					title: '删除记录',
					content: `确认删除 ${this.formatDate(r.record_date)} (${r.weight} kg) 的记录？`,
					success: async (res) => {
						if (res.confirm) {
							try {
								await deleteWeight(r.id)
								uni.showToast({ title: '已删除', icon: 'success' })
								this.refresh()
							} catch (e) {}
						}
					}
				})
			},
			addWeight() {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/weight/add' })
			},
			goBack() { uni.navigateBack() },
			formatDate(d) {
				if (!d) return ''
				const date = new Date(d)
				return (date.getMonth()+1) + '月' + date.getDate() + '日'
			},
			getTrend(curr, prev) {
				const diff = (curr.weight - prev.weight).toFixed(1)
				if (diff > 0) return { text: '+' + diff, cls: 'trend-up' }
				if (diff < 0) return { text: diff, cls: 'trend-down' }
				return { text: '持平', cls: 'trend-flat' }
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-xl;
	padding-bottom: 60rpx;
	min-height: 100vh;
	background: $color-bg;
}

.header-action {
	font-size: $font-footnote;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 8rpx 18rpx;
	border-radius: $radius-full;
	font-weight: 600;
}

.trend-summary-strip {
	display: flex;
	align-items: center;
	margin-top: $spacing-md;
	padding-top: $spacing-md;
	border-top: 0.5rpx solid $color-separator;
}

.ts-cell {
	flex: 1;
	text-align: center;
}

.ts-label {
	display: block;
	font-size: 20rpx;
	color: $color-label-tertiary;
	margin-bottom: 4rpx;
}

.ts-val {
	display: block;
	font-size: $font-footnote;
	font-weight: 700;
	color: $color-label;

	&.down { color: $color-green; }
	&.up { color: $color-orange; }
}

.ts-divider {
	width: 1rpx;
	height: 36rpx;
	background: $color-separator;
}

// --- Goal Card ---
.goal-card {
	@include card;
	padding: $spacing-lg $spacing-xl;
	margin-bottom: $spacing-md;
	@include press-effect;
}

.goal-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-md;
}

.goal-left {
	display: flex;
	align-items: center;
	gap: $spacing-md;
}

.goal-icon {
	width: 56rpx;
	height: 56rpx;
	border-radius: $radius-sm;
	background: var(--accent-fill);
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.goal-title {
	display: block;
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.goal-sub {
	display: block;
	font-size: $font-caption1;
	color: $color-label-tertiary;
	margin-top: 2rpx;
}

.goal-right { flex-shrink: 0; }

.goal-val {
	font-size: $font-headline;
	font-weight: 700;
	color: var(--accent-text);
}

.goal-set-link {
	font-size: $font-footnote;
	color: var(--accent-text);
	font-weight: 600;
}

.goal-eta-strip {
	margin-top: 16rpx;
	padding: 12rpx 18rpx;
	border-radius: 16rpx;
	background: var(--fill-2);
	&.on_track, &.reached {
		background: var(--accent-tint);
		.goal-eta-text { color: var(--accent-text); }
	}
	&.off_track {
		background: var(--orange-tint);
		.goal-eta-text { color: var(--orange); }
	}
}
.goal-eta-text {
	font-size: 22rpx;
	font-weight: 600;
	color: var(--label-2);
	line-height: 1.4;
}

// --- Section Card (Chart + Snapshot) ---
.section-card {
	@include card;
	padding: $spacing-lg;
	margin-bottom: $spacing-md;
}

.section-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: $spacing-md;
}

.section-title {
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.section-meta {
	font-size: $font-caption1;
	color: $color-label-tertiary;
}

.snapshot-grid {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 12rpx;
}

.snapshot-tile {
	background: $color-fill;
	border-radius: $radius-md;
	padding: 16rpx 14rpx;
	display: flex;
	flex-direction: column;
	gap: 6rpx;
}

.snapshot-head {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.snapshot-dot {
	width: 10rpx;
	height: 10rpx;
	border-radius: 50%;
}

.snapshot-name {
	font-size: 22rpx;
	color: $color-label-tertiary;
	font-weight: 500;
}

.snapshot-val-row {
	display: flex;
	align-items: baseline;
	gap: 4rpx;
}

.snapshot-val {
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.snapshot-unit {
	font-size: 20rpx;
	color: $color-label-quaternary;
}

.snapshot-delta {
	font-size: 20rpx;
	color: $color-label-tertiary;
	font-weight: 600;

	&.down { color: $color-green; }
	&.up { color: $color-orange; }
}

// --- Weight Card ---
.weight-card {
	@include card;
	margin-bottom: $spacing-sm;

	.weight-row {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}

	.weight-left {
		.weight-main {
			display: flex;
			align-items: baseline;

			.weight-val {
				font-size: 52rpx;
				font-weight: 700;
				color: $color-label;
				letter-spacing: -2rpx;
				font-variant-numeric: tabular-nums;
			}
			.weight-unit {
				font-size: $font-footnote;
				color: $color-label-quaternary;
				margin-left: 6rpx;
			}
		}
		.weight-bmi {
			display: block;
			font-size: $font-caption1;
			color: $color-label-quaternary;
			margin-top: 2rpx;
		}
	}

	.weight-right {
		text-align: right;

		.weight-date {
			display: block;
			font-size: $font-footnote;
			color: $color-label-quaternary;
		}
		.weight-right-bottom {
			display: flex;
			align-items: center;
			justify-content: flex-end;
			gap: $spacing-md;
			margin-top: 8rpx;
		}
		.weight-trend {
			font-size: $font-footnote;
			font-weight: 600;
			font-variant-numeric: tabular-nums;

			.trend-up { color: $color-red; }
			.trend-down { color: $color-green; }
			.trend-flat { color: $color-label-quaternary; }
		}
		.weight-delete {
			font-size: $font-caption1;
			color: $color-red;
			font-weight: 500;
			padding: 4rpx 8rpx;
			&:active { opacity: 0.5; }
		}
	}
}

.record-extras {
	margin-top: $spacing-sm;
	padding-top: $spacing-sm;
	border-top: 0.5rpx solid $color-separator;
}

.extra-tags {
	display: flex;
	flex-wrap: wrap;
	gap: 8rpx;
}

.extra-tag {
	font-size: 22rpx;
	color: $color-label-secondary;
	background: $color-fill;
	padding: 4rpx 12rpx;
	border-radius: 10rpx;
}

.extra-note {
	display: block;
	margin-top: 8rpx;
	font-size: $font-caption1;
	color: $color-label-tertiary;
}

.empty {
	@include empty-state;
}

// --- Modal ---
.modal-mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.45);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 999;
	padding: $spacing-xl;
}

.modal-box {
	width: 100%;
	max-width: 600rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-xl;
}

.modal-title {
	display: block;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.modal-desc {
	display: block;
	font-size: $font-caption1;
	color: $color-label-tertiary;
	margin-top: 6rpx;
}

.modal-input-row {
	display: flex;
	align-items: center;
	background: $color-fill;
	border-radius: $radius-md;
	padding: $spacing-md $spacing-lg;
	margin: $spacing-lg 0;
}

.modal-input {
	flex: 1;
	font-size: $font-title3;
	font-weight: 600;
	color: $color-label;
	font-variant-numeric: tabular-nums;
}

.modal-unit {
	font-size: $font-subhead;
	color: $color-label-tertiary;
	margin-left: $spacing-sm;
}

.modal-actions {
	display: flex;
	gap: $spacing-sm;
}

.modal-btn {
	flex: 1;
	height: 84rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;
	@include press-effect;

	&.cancel {
		background: $color-fill;
		color: $color-label-secondary;
	}
	&.confirm {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.weight-edit {
	font-size: $font-caption1;
	color: var(--accent-text);
	font-weight: 600;
	padding: 4rpx 8rpx;
}

.edit-modal-box {
	max-width: 660rpx;
}

.edit-fields-scroll {
	max-height: 54vh;
	margin: $spacing-md 0;
}

.edit-weight-row,
.edit-note-row {
	margin-bottom: $spacing-sm;
}

.ef-label {
	display: block;
	font-size: 22rpx;
	color: $color-label-secondary;
	font-weight: 600;
	margin-bottom: 6rpx;
}

.ef-input {
	width: 100%;
	height: 74rpx;
	padding: 0 18rpx;
	background: $color-fill;
	border-radius: 14rpx;
	font-size: $font-subhead;
	color: $color-label;
	box-sizing: border-box;
	&.main {
		font-size: $font-headline;
		font-weight: 700;
	}
}

.edit-measure-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 12rpx;
	margin-bottom: $spacing-sm;
}

.ef-tile-label {
	display: block;
	font-size: 20rpx;
	color: $color-label-tertiary;
	margin-bottom: 6rpx;
}
</style>
