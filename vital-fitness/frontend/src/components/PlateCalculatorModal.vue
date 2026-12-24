<template>
	<view v-if="visible" class="plate-mask" @tap="$emit('close')">
		<view class="plate-sheet" @tap.stop>
			<view class="sheet-handle"></view>
			<view class="sheet-head">
				<text class="sheet-title">杠铃片配重与 1RM 速算</text>
				<text class="sheet-close" @tap="$emit('close')">关闭</text>
			</view>

			<!-- 空杆选择 -->
			<view class="bar-row">
				<text class="bar-label">空杆重量</text>
				<view class="bar-chips">
					<text
						v-for="b in barOptions"
						:key="b.value"
						class="bar-chip tabular-nums"
						:class="{ active: barWeight === b.value }"
						@tap="selectBar(b.value)"
					>{{ b.label }}</text>
				</view>
			</view>

			<!-- 总重量与单边配重可视化 -->
			<view class="barbell-visual">
				<view class="bv-summary">
					<view>
						<text class="bv-total tabular-nums">{{ totalWeight }} {{ unit }}</text>
						<text class="bv-sub tabular-nums">单边 {{ perSideWeight }} {{ unit }} · 空杆 {{ barWeight }} {{ unit }}</text>
					</view>
					<text class="bv-reset" @tap="clearPlates">清空挂片</text>
				</view>

				<view class="sleeve-diagram">
					<view class="bar-shaft"></view>
					<view class="bar-collar"></view>
					<view class="plates-stack">
						<view
							v-for="(p, idx) in visualPlateBlocks"
							:key="idx"
							class="plate-block"
							:style="{
								height: p.height + 'rpx',
								backgroundColor: p.color,
								color: p.textColor
							}"
						>
							<text class="plate-block-txt">{{ p.weight }}</text>
						</view>
						<text v-if="visualPlateBlocks.length === 0" class="empty-sleeve">仅空杆（点下方杠铃片增减）</text>
					</view>
					<view class="bar-end"></view>
				</view>

				<text v-if="breakdownRemainder > 0" class="bv-warn tabular-nums">
					注：原重量剩余 {{ breakdownRemainder }}{{ unit }} 无法用标准片精确配平
				</text>
			</view>

			<!-- 点选杠铃片加减（单边） -->
			<text class="section-sub">点击增减单边杠铃片（两侧自动 ×2）</text>
			<view class="plate-picker-grid">
				<view v-for="spec in plateSpecs" :key="spec.weight" class="plate-ctrl-card">
					<view class="pc-dot" :style="{ backgroundColor: spec.color }"></view>
					<text class="pc-weight tabular-nums">{{ spec.weight }}</text>
					<view class="pc-ops">
						<text class="pc-btn" :class="{ disabled: !plateCounts[spec.weight] }" @tap="adjustPlate(spec.weight, -1)">−</text>
						<text class="pc-cnt tabular-nums">{{ plateCounts[spec.weight] || 0 }}</text>
						<text class="pc-btn plus" @tap="adjustPlate(spec.weight, 1)">+</text>
					</view>
				</view>
			</view>

			<!-- 1RM 百分比速查（若当前组有次数） -->
			<view v-if="oneRMInfo.estimated1RM > 0" class="orm-box">
				<view class="orm-head">
					<text class="orm-title">1RM 百分比速查</text>
					<text class="orm-val tabular-nums">预估 1RM ≈ {{ oneRMInfo.estimated1RM }} {{ unit }}</text>
				</view>
				<scroll-view scroll-x class="orm-scroll" :show-scrollbar="false">
					<view class="orm-row">
						<view
							v-for="row in oneRMInfo.rows"
							:key="row.pct"
							class="orm-chip"
							@tap="applyTargetWeight(row.weight)"
						>
							<text class="orm-pct tabular-nums">{{ row.pct }}%</text>
							<text class="orm-w tabular-nums">{{ row.weight }}</text>
							<text class="orm-r">{{ row.repsHint }}</text>
						</view>
					</view>
				</scroll-view>
			</view>

			<!-- 热身组递进规划（点击任意热身组可预览该重量单边配重） -->
			<view v-if="warmupSets.length > 0" class="orm-box">
				<view class="orm-head">
					<text class="orm-title">热身组递进规划</text>
					<text class="orm-val tabular-nums">目标 {{ totalWeight }} {{ unit }}</text>
				</view>
				<scroll-view scroll-x class="orm-scroll" :show-scrollbar="false">
					<view class="orm-row">
						<view
							v-for="w in warmupSets"
							:key="w.stage"
							class="orm-chip"
							@tap="applyTargetWeight(w.weight)"
						>
							<text class="orm-pct tabular-nums">{{ w.stage }} · {{ w.hint }}</text>
							<text class="orm-w tabular-nums">{{ w.weight }} {{ unit }}</text>
							<text class="orm-r tabular-nums">× {{ w.reps }} 次</text>
						</view>
					</view>
				</scroll-view>
			</view>

			<view class="plate-apply-btn" @tap="applyToSet">
				<text>填入当前组（{{ totalWeight }} {{ unit }}）</text>
			</view>
		</view>
	</view>
</template>

<script>
import {
	getPlateSpecs,
	calculateBarbellPlates,
	computeTotalFromPlates,
	buildOneRMPercentages,
	buildWarmupSets
} from '../utils/plateCalc'

export default {
	name: 'PlateCalculatorModal',
	props: {
		visible: { type: Boolean, default: false },
		initialWeight: { type: [Number, String], default: 60 },
		initialReps: { type: [Number, String], default: 8 },
		unit: { type: String, default: 'kg' }
	},
	emits: ['close', 'apply'],
	data() {
		return {
			barWeight: 20,
			plateCounts: {},
			breakdownRemainder: 0
		}
	},
	computed: {
		barOptions() {
			return this.unit === 'lbs'
				? [
					{ label: '45 lbs', value: 45 },
					{ label: '35 lbs', value: 35 },
					{ label: '0 (无杆)', value: 0 }
				]
				: [
					{ label: '20kg 男杆', value: 20 },
					{ label: '15kg 女杆', value: 15 },
					{ label: '10kg 短杆', value: 10 },
					{ label: '0 无杆', value: 0 }
				]
		},
		plateSpecs() {
			return getPlateSpecs(this.unit)
		},
		totalWeight() {
			return computeTotalFromPlates(this.plateCounts, this.barWeight)
		},
		perSideWeight() {
			return Math.max(0, Math.round(((this.totalWeight - this.barWeight) / 2) * 100) / 100)
		},
		visualPlateBlocks() {
			const list = []
			for (const spec of this.plateSpecs) {
				const cnt = Number(this.plateCounts[spec.weight] || 0)
				for (let i = 0; i < Math.min(cnt, 8); i++) {
					list.push(spec)
				}
			}
			return list
		},
		oneRMInfo() {
			return buildOneRMPercentages(this.totalWeight, this.initialReps || 8)
		},
		warmupSets() {
			return buildWarmupSets(this.totalWeight, this.barWeight, this.unit)
		}
	},
	watch: {
		visible(val) {
			if (val) {
				this.barWeight = this.unit === 'lbs' ? 45 : 20
				this.syncFromWeight(Number(this.initialWeight) || this.barWeight)
			}
		}
	},
	methods: {
		syncFromWeight(target) {
			const res = calculateBarbellPlates(target, this.barWeight, this.unit)
			const counts = {}
			for (const p of res.plates) {
				counts[p.weight] = p.count
			}
			this.plateCounts = counts
			this.breakdownRemainder = res.remainder
		},
		selectBar(val) {
			const curTotal = this.totalWeight
			this.barWeight = val
			this.syncFromWeight(Math.max(val, curTotal))
		},
		adjustPlate(weight, delta) {
			const cur = Number(this.plateCounts[weight] || 0)
			const next = Math.max(0, Math.min(10, cur + delta))
			this.plateCounts = { ...this.plateCounts, [weight]: next }
			this.breakdownRemainder = 0
		},
		clearPlates() {
			this.plateCounts = {}
			this.breakdownRemainder = 0
		},
		applyTargetWeight(w) {
			this.syncFromWeight(w)
		},
		applyToSet() {
			this.$emit('apply', String(this.totalWeight))
			this.$emit('close')
		}
	}
}
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.plate-mask {
	position: fixed;
	top: 0;
	right: 0;
	bottom: 0;
	left: 0;
	inset: 0;
	background: rgba(0, 0, 0, 0.52);
	z-index: 1250;
	display: flex;
	align-items: flex-end;
}

.plate-sheet {
	width: 100%;
	max-height: 88vh;
	overflow-y: auto;
	background: $color-bg-elevated;
	border-radius: 32rpx 32rpx 0 0;
	padding: 16rpx $spacing-lg calc(28rpx + env(safe-area-inset-bottom));
}

.sheet-handle {
	width: 72rpx;
	height: 8rpx;
	border-radius: 999rpx;
	background: $color-separator-opaque;
	margin: 0 auto 16rpx;
}

.sheet-head {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;
}

.sheet-title {
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.sheet-close {
	font-size: $font-subhead;
	color: var(--accent-text);
	font-weight: 600;
	padding: 6rpx 10rpx;
}

.bar-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: $spacing-md;
}

.bar-label {
	font-size: $font-footnote;
	color: $color-label-secondary;
	font-weight: 600;
	flex-shrink: 0;
}

.bar-chips {
	display: flex;
	flex-wrap: wrap;
	gap: 8rpx;
	justify-content: flex-end;
}

.bar-chip {
	padding: 8rpx 16rpx;
	border-radius: 999rpx;
	background: $color-fill;
	color: $color-label-secondary;
	font-size: 22rpx;
	font-weight: 600;
	&.active {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.barbell-visual {
	background: $color-fill;
	border-radius: $radius-lg;
	padding: $spacing-md;
	margin-bottom: $spacing-md;
}

.bv-summary {
	display: flex;
	justify-content: space-between;
	align-items: flex-start;
	margin-bottom: 18rpx;
}

.bv-total {
	display: block;
	font-size: 44rpx;
	font-weight: 800;
	color: $color-label;
	line-height: 1.1;
}

.bv-sub {
	display: block;
	font-size: 22rpx;
	color: $color-label-tertiary;
	margin-top: 4rpx;
}

.bv-reset {
	font-size: 22rpx;
	color: $color-red;
	font-weight: 600;
	padding: 6rpx 12rpx;
}

.sleeve-diagram {
	height: 132rpx;
	display: flex;
	align-items: center;
	overflow-x: auto;
	padding: 8rpx 0;
}

.bar-shaft {
	width: 56rpx;
	height: 14rpx;
	background: #6B7280;
	border-radius: 6rpx 0 0 6rpx;
	flex-shrink: 0;
}

.bar-collar {
	width: 16rpx;
	height: 44rpx;
	background: #4B5563;
	border-radius: 4rpx;
	margin-right: 4rpx;
	flex-shrink: 0;
}

.plates-stack {
	display: flex;
	align-items: center;
	gap: 6rpx;
	min-height: 112rpx;
}

.plate-block {
	width: 40rpx;
	border-radius: 8rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	box-shadow: inset 0 0 0 1rpx rgba(0, 0, 0, 0.12);
}

.plate-block-txt {
	font-size: 18rpx;
	font-weight: 800;
}

.empty-sleeve {
	font-size: 22rpx;
	color: $color-label-tertiary;
	padding: 0 16rpx;
}

.bar-end {
	width: 64rpx;
	height: 18rpx;
	background: #9CA3AF;
	border-radius: 0 6rpx 6rpx 0;
	margin-left: 4rpx;
	flex-shrink: 0;
}

.bv-warn {
	display: block;
	font-size: 20rpx;
	color: #FF9500;
	margin-top: 8rpx;
}

.section-sub {
	display: block;
	font-size: 22rpx;
	color: $color-label-tertiary;
	margin-bottom: 10rpx;
}

.plate-picker-grid {
	display: grid;
	grid-template-columns: repeat(4, 1fr);
	gap: 10rpx;
	margin-bottom: $spacing-md;
}

.plate-ctrl-card {
	background: $color-fill;
	border-radius: 16rpx;
	padding: 12rpx 8rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	gap: 6rpx;
}

.pc-dot {
	width: 16rpx;
	height: 16rpx;
	border-radius: 50%;
	border: 1rpx solid rgba(0, 0, 0, 0.16);
}

.pc-weight {
	font-size: 26rpx;
	font-weight: 700;
	color: $color-label;
}

.pc-ops {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.pc-btn {
	width: 38rpx;
	height: 38rpx;
	line-height: 36rpx;
	text-align: center;
	border-radius: 10rpx;
	background: $color-bg-elevated;
	color: $color-label;
	font-size: 24rpx;
	font-weight: 700;
	&.plus {
		background: var(--accent-tint);
		color: var(--accent-text);
	}
	&.disabled {
		opacity: 0.35;
	}
}

.pc-cnt {
	font-size: 24rpx;
	font-weight: 700;
	color: $color-label;
	min-width: 24rpx;
	text-align: center;
}

.orm-box {
	background: $color-fill;
	border-radius: $radius-lg;
	padding: 14rpx 16rpx;
	margin-bottom: $spacing-md;
}

.orm-head {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 10rpx;
}

.orm-title {
	font-size: 22rpx;
	font-weight: 600;
	color: $color-label-secondary;
}

.orm-val {
	font-size: 22rpx;
	font-weight: 700;
	color: var(--accent-text);
}

.orm-scroll {
	width: 100%;
	white-space: nowrap;
}

.orm-row {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: 10rpx;
}

.orm-chip {
	background: $color-bg-elevated;
	border-radius: 14rpx;
	padding: 10rpx 16rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	flex-shrink: 0;
	white-space: nowrap;
	min-width: 104rpx;
	@include press-effect;
}

.orm-pct {
	font-size: 20rpx;
	color: var(--accent-text);
	font-weight: 700;
}

.orm-w {
	font-size: 26rpx;
	font-weight: 700;
	color: $color-label;
}

.orm-r {
	font-size: 18rpx;
	color: $color-label-tertiary;
}

.plate-apply-btn {
	@include primary-button;
	text {
		color: #ffffff;
		font-size: $font-headline;
		font-weight: 600;
	}
}
</style>
