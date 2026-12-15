<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="nav-bar">
			<text class="nav-back" @tap="goBack">‹ 返回</text>
			<text class="nav-title">记录体重与围度</text>
			<view class="nav-placeholder"></view>
		</view>

		<view class="card weight-card">
			<view class="weight-input-area" @tap="focusInput">
				<view class="weight-value-row">
					<text class="weight-value" :class="{ placeholder: !weight }">{{ weight || '0' }}</text>
					<text class="weight-unit">kg</text>
				</view>
				<text class="weight-hint">点击输入体重</text>
				<view v-if="previewBMI" class="bmi-preview">
					<text class="bmi-badge" :class="bmiLevel.cls">预计 BMI {{ previewBMI }} · {{ bmiLevel.label }}</text>
				</view>
				<input
					ref="weightInput"
					type="digit"
					v-model="weight"
					class="hidden-input"
					:focus="inputFocused"
					@focus="inputFocused = true"
					@blur="inputFocused = false"
					placeholder=""
				/>
			</view>
		</view>

		<!-- 记录日期 & 身高 -->
		<view class="card meta-card">
			<picker mode="date" :value="recordDate" :end="todayKey" @change="onDateChange">
				<view class="meta-row">
					<view class="meta-left">
						<AppleIcon name="calendar" color="#0062CE" :size="30" />
						<text class="meta-label">记录日期</text>
					</view>
					<view class="meta-right">
						<text class="meta-val">{{ recordDate === todayKey ? '今天 (' + recordDate + ')' : recordDate }}</text>
						<text class="meta-chevron">›</text>
					</view>
				</view>
			</picker>
			<view class="meta-divider"></view>
			<view class="meta-row">
				<view class="meta-left">
					<AppleIcon name="scale" color="#00A8C8" :size="30" />
					<text class="meta-label">身高 (cm)</text>
				</view>
				<view class="meta-right">
					<input
						type="digit"
						v-model="height"
						class="height-input"
						placeholder="用于自动算 BMI"
					/>
				</view>
			</view>
		</view>

		<!-- 身体围度与体脂率（选填） -->
		<view class="card">
			<view class="measure-head" @tap="showMeasurements = !showMeasurements">
				<view class="measure-head-left">
					<text class="measure-title">身体围度与体脂率</text>
					<text class="measure-tag">{{ filledMeasurementCount > 0 ? '已填 ' + filledMeasurementCount + ' 项' : '选填' }}</text>
				</view>
				<view class="measure-head-right">
					<text
						v-if="hasLastMeasurements"
						class="measure-reuse"
						@tap.stop="applyLastMeasurements"
					>
						复用上次
					</text>
					<text class="measure-toggle">{{ showMeasurements ? '收起' : '展开' }}</text>
				</view>
			</view>

			<view v-if="showMeasurements" class="measure-body">
				<view class="measure-grid">
					<view v-for="f in measurementFields" :key="f.key" class="measure-item">
						<view class="measure-item-head">
							<view class="measure-dot" :style="{ backgroundColor: f.color }"></view>
							<text class="measure-label">{{ f.label }}</text>
							<text class="measure-unit">{{ f.unit }}</text>
						</view>
						<input
							type="digit"
							v-model="measurements[f.key]"
							class="measure-input"
							:placeholder="f.placeholder"
						/>
					</view>
				</view>

				<view class="note-row">
					<text class="note-label">备注</text>
					<input
						type="text"
						v-model="note"
						class="note-input"
						maxlength="100"
						placeholder="如：晨起空腹 / 训后充血"
					/>
				</view>
			</view>
		</view>

		<!-- 快捷选择 -->
		<view class="card">
			<text class="card-label">快捷选择体重 (kg)</text>
			<view class="quick-grid">
				<text v-for="w in quickWeights" :key="w" class="quick-chip"
					:class="{ active: weight === String(w) }" @tap="weight = String(w)">
					{{ w }}
				</text>
			</view>
		</view>

		<view class="bottom-action">
			<view class="save-btn" :class="{ loading: saving }" @tap="save">
				<text>{{ saving ? '保存中...' : '保存记录' }}</text>
			</view>
		</view>
	</view>
</template>

<script>
	import { createWeight, getWeights } from '../../api/weight'
	import { getProfile } from '../../api/user'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import { BODY_MEASUREMENT_FIELDS } from '../../utils/statsChart'
	import AppleIcon from '../../components/AppleIcon.vue'

	function formatLocalDate(d = new Date()) {
		const y = d.getFullYear()
		const m = String(d.getMonth() + 1).padStart(2, '0')
		const day = String(d.getDate()).padStart(2, '0')
		return `${y}-${m}-${day}`
	}

	export default {
		components: { AppleIcon },
		data() {
			const today = formatLocalDate()
			return {
				saving: false,
				weight: '',
				height: '',
				todayKey: today,
				recordDate: today,
				inputFocused: false,
				showMeasurements: true,
				measurementFields: BODY_MEASUREMENT_FIELDS,
				measurements: {
					body_fat: '',
					waist: '',
					chest: '',
					arm: '',
					hip: '',
					thigh: ''
				},
				lastMeasurementSnapshot: {},
				note: '',
				quickWeights: [45, 50, 55, 60, 65, 70, 75, 80, 85, 90]
			}
		},
		computed: {
			topPadding() {
				const app = getApp()
				return (app.globalData?.customBarHeight || 88) + 8
			},
			previewBMI() {
				const w = parseFloat(this.weight)
				const h = parseFloat(this.height)
				if (!w || w <= 0 || !h || h <= 0) return ''
				const hm = h / 100
				return (w / (hm * hm)).toFixed(1)
			},
			bmiLevel() {
				const bmi = parseFloat(this.previewBMI)
				if (!bmi) return { label: '', cls: '' }
				if (bmi < 18.5) return { label: '偏瘦', cls: 'bmi-low' }
				if (bmi < 24) return { label: '正常', cls: 'bmi-ok' }
				if (bmi < 28) return { label: '超重', cls: 'bmi-warn' }
				return { label: '肥胖', cls: 'bmi-high' }
			},
			filledMeasurementCount() {
				return BODY_MEASUREMENT_FIELDS.filter(f => parseFloat(this.measurements[f.key]) > 0).length
			},
			hasLastMeasurements() {
				return Object.keys(this.lastMeasurementSnapshot).length > 0
			}
		},
		onShow() {
			this.loadProfileHeight()
			this.loadLastMeasurements()
		},
		methods: {
			goBack() { uni.navigateBack() },
			focusInput() {
				this.inputFocused = true
			},
			onDateChange(e) {
				this.recordDate = e.detail.value
			},
			async loadProfileHeight() {
				if (!checkLoggedIn()) return
				try {
					const res = await getProfile()
					const profile = res?.data
					if (profile?.height > 0 && !this.height) {
						this.height = String(profile.height)
					}
				} catch (e) {}
			},
			async loadLastMeasurements() {
				if (!checkLoggedIn()) return
				try {
					const res = await getWeights({ page: 1, page_size: 10 })
					const list = res?.data || []
					const snapshot = {}
					for (const f of BODY_MEASUREMENT_FIELDS) {
						const found = list.find(r => Number(r[f.key] || 0) > 0)
						if (found) snapshot[f.key] = String(found[f.key])
					}
					this.lastMeasurementSnapshot = snapshot
				} catch (e) {}
			},
			applyLastMeasurements() {
				this.showMeasurements = true
				for (const f of BODY_MEASUREMENT_FIELDS) {
					if (this.lastMeasurementSnapshot[f.key]) {
						this.measurements[f.key] = this.lastMeasurementSnapshot[f.key]
					}
				}
				uni.showToast({ title: '已带入上次围度', icon: 'none' })
			},
			async save() {
				const w = parseFloat(this.weight)
				if (!w || w <= 0) {
					uni.showToast({ title: '请输入体重', icon: 'none' })
					return
				}
				if (!checkLoggedIn()) { requireLogin(); return }
				this.saving = true
				try {
					const h = parseFloat(this.height)
					const recordISO = this.recordDate === this.todayKey
						? new Date().toISOString()
						: new Date(this.recordDate + 'T12:00:00').toISOString()
					const payload = {
						record_date: recordISO,
						weight: w
					}
					if (h > 0) payload.height = h
					for (const f of BODY_MEASUREMENT_FIELDS) {
						const v = parseFloat(this.measurements[f.key])
						if (v > 0) payload[f.key] = v
					}
					if (this.note && this.note.trim()) {
						payload.note = this.note.trim()
					}
					await createWeight(payload)
					uni.showToast({ title: '保存成功', icon: 'success' })
					setTimeout(() => uni.navigateBack(), 900)
				} catch (e) {} finally { this.saving = false }
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-xl;
	padding-bottom: 180rpx;
	min-height: 100vh;
	background: $color-bg;
}

.nav-bar {
	@include nav-bar;
	.nav-back { font-size: $font-callout; color: $color-primary; font-weight: 500; }
	.nav-title { font-size: $font-headline; font-weight: 600; color: $color-label; }
	.nav-placeholder { width: 80rpx; }
}

.card {
	@include card;
	margin-bottom: $spacing-md;
	.card-label { @include card-label; }
}

// --- Weight Input Area ---
.weight-card {
	padding: $spacing-2xl $spacing-xl;
}

.weight-input-area {
	text-align: center;
	position: relative;
}

.weight-value-row {
	display: flex;
	align-items: baseline;
	justify-content: center;
	margin-bottom: $spacing-sm;
}

.weight-value {
	font-size: 112rpx;
	font-weight: 700;
	color: $color-label;
	letter-spacing: -4rpx;
	font-variant-numeric: tabular-nums;
	line-height: 1;

	&.placeholder {
		color: $color-separator-opaque;
	}
}

.weight-unit {
	font-size: $font-title2;
	color: $color-label-quaternary;
	font-weight: 500;
	margin-left: $spacing-sm;
}

.weight-hint {
	display: block;
	font-size: $font-caption1;
	color: $color-label-quaternary;
	margin-top: $spacing-xs;
}

.bmi-preview {
	margin-top: $spacing-md;
}

.bmi-badge {
	display: inline-block;
	padding: 8rpx 20rpx;
	border-radius: $radius-full;
	font-size: $font-caption1;
	font-weight: 600;
	font-variant-numeric: tabular-nums;
	background: $color-fill;
	color: $color-label-secondary;

	&.bmi-ok { background: rgba(52, 199, 89, 0.14); color: $color-green; }
	&.bmi-low { background: rgba(0, 168, 200, 0.14); color: $color-teal; }
	&.bmi-warn { background: rgba(255, 149, 0, 0.14); color: $color-orange; }
	&.bmi-high { background: rgba(255, 59, 48, 0.14); color: $color-red; }
}

.hidden-input {
	position: absolute;
	left: 0;
	top: 0;
	width: 100%;
	height: 100%;
	opacity: 0;
}

// --- Meta Card ---
.meta-card {
	padding: $spacing-sm $spacing-xl;
}

.meta-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	min-height: 88rpx;
}

.meta-left {
	display: flex;
	align-items: center;
	gap: $spacing-sm;
}

.meta-label {
	font-size: $font-subhead;
	color: $color-label;
	font-weight: 500;
}

.meta-right {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.meta-val {
	font-size: $font-subhead;
	color: $color-label-secondary;
	font-variant-numeric: tabular-nums;
}

.meta-chevron {
	font-size: 32rpx;
	color: $color-label-quaternary;
}

.height-input {
	width: 220rpx;
	text-align: right;
	font-size: $font-subhead;
	color: $color-label;
	font-variant-numeric: tabular-nums;
}

.meta-divider {
	height: 0.5rpx;
	background: $color-separator;
}

// --- Body Measurements ---
.measure-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.measure-head-left {
	display: flex;
	align-items: center;
	gap: 12rpx;
}

.measure-title {
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.measure-tag {
	font-size: 20rpx;
	color: $color-label-tertiary;
	background: $color-fill;
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
}

.measure-head-right {
	display: flex;
	align-items: center;
	gap: 16rpx;
}

.measure-reuse {
	font-size: $font-caption1;
	color: $color-primary;
	font-weight: 600;
}

.measure-toggle {
	font-size: $font-caption1;
	color: $color-label-tertiary;
}

.measure-body {
	margin-top: $spacing-md;
}

.measure-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: $spacing-sm;
}

.measure-item {
	background: $color-fill;
	border-radius: $radius-md;
	padding: 16rpx 18rpx;
}

.measure-item-head {
	display: flex;
	align-items: center;
	gap: 8rpx;
	margin-bottom: 8rpx;
}

.measure-dot {
	width: 10rpx;
	height: 10rpx;
	border-radius: 50%;
}

.measure-label {
	font-size: $font-caption1;
	font-weight: 600;
	color: $color-label-secondary;
}

.measure-unit {
	margin-left: auto;
	font-size: 20rpx;
	color: $color-label-quaternary;
}

.measure-input {
	font-size: $font-callout;
	font-weight: 600;
	color: $color-label;
	font-variant-numeric: tabular-nums;
	height: 48rpx;
}

.note-row {
	margin-top: $spacing-md;
	padding-top: $spacing-md;
	border-top: 0.5rpx solid $color-separator;
	display: flex;
	align-items: center;
	gap: $spacing-md;
}

.note-label {
	font-size: $font-footnote;
	color: $color-label-tertiary;
	flex-shrink: 0;
}

.note-input {
	flex: 1;
	font-size: $font-footnote;
	color: $color-label;
}

// --- Quick Grid ---
.quick-grid {
	display: flex;
	flex-wrap: wrap;
	gap: $spacing-sm;

	.quick-chip {
		width: calc(20% - #{$spacing-sm});
		text-align: center;
		padding: $spacing-md 0;
		background: $color-fill;
		border-radius: $radius-md;
		font-size: $font-subhead;
		font-weight: 600;
		color: $color-label-tertiary;
		font-variant-numeric: tabular-nums;
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);

		&.active {
			background: var(--accent-fill);
			color: #ffffff;
		}
		&:active { transform: scale(0.94); }
	}
}

// --- Bottom Action ---
.bottom-action {
	@include bottom-action-bar;
	.save-btn { @include primary-button; }
}
</style>
