<template>
	<view v-if="visible && restLeft > 0" class="rest-overlay" @tap.stop>
		<!-- 动态氛围背光 -->
		<view class="ambient-glow" :class="phaseClass"></view>

		<view class="rest-shell" :style="{ paddingTop: topOffset + 'px' }">
			<!-- 顶部栏 -->
			<view class="rest-top">
				<view class="rest-pill-tag">
					<view class="live-pulse" :class="phaseClass"></view>
					<text>{{ phaseLabel }}</text>
				</view>
				<text class="minimize-btn" @tap="emit('minimize')">收起 ›</text>
			</view>

			<!-- 中央巨型倒计时环 -->
			<view class="ring-stage">
				<view class="ring-outer" :class="{ urgent: restLeft <= 3 }" :style="ringStyle">
					<view class="ring-inner">
						<text class="ring-eyebrow">{{ exerciseName || '组间恢复' }}</text>
						<text class="ring-clock tabular-nums" :class="phaseClass">{{ clockText }}</text>
						<text class="ring-sub tabular-nums">目标 {{ totalSeconds }}s</text>
					</view>
				</view>

				<!-- 快速加减时间 -->
				<view class="ring-adjust-row">
					<view class="adj-pill" @tap="emit('adjust', -15)">
						<text class="tabular-nums">-15s</text>
					</view>
					<view class="adj-pill" @tap="emit('adjust', 15)">
						<text class="tabular-nums">+15s</text>
					</view>
					<view class="adj-pill" @tap="emit('adjust', 30)">
						<text class="tabular-nums">+30s</text>
					</view>
				</view>
			</view>

			<!-- 下一组预告卡片 -->
			<view v-if="nextPreview" class="next-preview-card">
				<view class="np-head">
					<text class="np-badge">{{ nextPreview.allDone ? '全部完成' : '下一组预告' }}</text>
					<text v-if="!nextPreview.allDone" class="np-set tabular-nums">
						第 {{ nextPreview.setNumber }} / {{ nextPreview.totalSets }} 组
					</text>
				</view>
				<text class="np-name">
					{{ nextPreview.allDone ? '本场计划组数已全部打卡！' : nextPreview.exerciseName }}
				</text>
				<text v-if="!nextPreview.allDone" class="np-target tabular-nums">
					{{ nextPreview.targetText }}
				</text>
			</view>

			<!-- 底部双按钮 -->
			<view class="rest-footer">
				<view class="btn-secondary" @tap="emit('minimize')">
					<text>后台计时</text>
				</view>
				<view class="btn-primary" @tap="emit('skip')">
					<text>跳过休息 · 开始下一组</text>
				</view>
			</view>
		</view>
	</view>
</template>

<script setup>
	import { computed } from 'vue'
	import { formatClock } from '../utils/workoutSession'

	const props = defineProps({
		visible: { type: Boolean, default: false },
		restLeft: { type: Number, default: 0 },
		totalSeconds: { type: Number, default: 90 },
		exerciseName: { type: String, default: '' },
		nextPreview: { type: Object, default: null },
		topOffset: { type: Number, default: 96 }
	})

	const emit = defineEmits(['adjust', 'skip', 'minimize'])

	const clockText = computed(() => formatClock(props.restLeft))

	const phaseClass = computed(() => {
		if (props.restLeft <= 3) return 'ready'
		if (props.restLeft <= 10) return 'warn'
		return 'calm'
	})

	const phaseLabel = computed(() => {
		if (props.restLeft <= 3) return '准备就绪 · 即将开组'
		if (props.restLeft <= 10) return '最后 10 秒 · 调整呼吸'
		return '组间恢复中'
	})

	const ringStyle = computed(() => {
		const total = Math.max(1, props.totalSeconds || 90)
		const ratio = Math.max(0, Math.min(1, props.restLeft / total))
		const deg = Math.round(ratio * 360)
		let color = '#3B82F6'
		if (props.restLeft <= 3) color = '#30D158'
		else if (props.restLeft <= 10) color = '#FF9F0A'
		return `background: conic-gradient(${color} 0deg ${deg}deg, rgba(255, 255, 255, 0.1) ${deg}deg 360deg);`
	})
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.rest-overlay {
	position: fixed;
	inset: 0;
	z-index: 1500;
	background: rgba(10, 13, 20, 0.94);
	backdrop-filter: blur(28px);
	-webkit-backdrop-filter: blur(28px);
	display: flex;
	flex-direction: column;
	overflow: hidden;
}

.ambient-glow {
	position: absolute;
	top: 18%;
	left: 50%;
	width: 560rpx;
	height: 560rpx;
	transform: translateX(-50%);
	border-radius: 50%;
	filter: blur(90px);
	opacity: 0.28;
	pointer-events: none;
	transition: background 0.5s ease;

	&.calm { background: #2563EB; }
	&.warn { background: #FF9F0A; }
	&.ready { background: #30D158; opacity: 0.42; }
}

.rest-shell {
	position: relative;
	z-index: 1;
	flex: 1;
	display: flex;
	flex-direction: column;
	justify-content: space-between;
	padding: 24px $spacing-xl calc(48rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.rest-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.rest-pill-tag {
	display: inline-flex;
	align-items: center;
	gap: 10rpx;
	padding: 10rpx 22rpx;
	border-radius: 999rpx;
	background: rgba(255, 255, 255, 0.08);
	text {
		font-size: 24rpx;
		font-weight: 600;
		color: rgba(255, 255, 255, 0.9);
	}
}

.live-pulse {
	width: 14rpx;
	height: 14rpx;
	border-radius: 50%;
	&.calm { background: #3B82F6; box-shadow: 0 0 12rpx #3B82F6; }
	&.warn { background: #FF9F0A; box-shadow: 0 0 12rpx #FF9F0A; }
	&.ready { background: #30D158; box-shadow: 0 0 16rpx #30D158; }
}

.minimize-btn {
	font-size: 28rpx;
	font-weight: 600;
	color: rgba(255, 255, 255, 0.72);
	padding: 10rpx 16rpx;
}

.ring-stage {
	display: flex;
	flex-direction: column;
	align-items: center;
	gap: 36rpx;
}

.ring-outer {
	width: 440rpx;
	height: 440rpx;
	border-radius: 50%;
	padding: 16rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	box-shadow: 0 24rpx 64rpx rgba(0, 0, 0, 0.45);
	transition: transform 0.22s ease;

	&.urgent {
		transform: scale(1.03);
	}
}

.ring-inner {
	width: 100%;
	height: 100%;
	border-radius: 50%;
	background: #0F141F;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding: 24rpx;
	box-sizing: border-box;
}

.ring-eyebrow {
	font-size: 24rpx;
	font-weight: 600;
	color: rgba(255, 255, 255, 0.56);
	max-width: 300rpx;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.ring-clock {
	font-size: 104rpx;
	font-weight: 800;
	line-height: 1.08;
	letter-spacing: -2rpx;
	margin: 12rpx 0 8rpx;
	color: #ffffff;
	&.warn { color: #FFB340; }
	&.ready { color: #30D158; }
}

.ring-sub {
	font-size: 22rpx;
	color: rgba(255, 255, 255, 0.42);
}

.ring-adjust-row {
	display: flex;
	align-items: center;
	gap: 18rpx;
}

.adj-pill {
	padding: 14rpx 30rpx;
	border-radius: 999rpx;
	background: rgba(255, 255, 255, 0.1);
	border: 1rpx solid rgba(255, 255, 255, 0.14);
	@include press-effect;
	text {
		font-size: 26rpx;
		font-weight: 700;
		color: #ffffff;
	}
}

.next-preview-card {
	background: rgba(255, 255, 255, 0.07);
	border: 1rpx solid rgba(255, 255, 255, 0.12);
	border-radius: 24rpx;
	padding: 24rpx 28rpx;
}

.np-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 10rpx;
}

.np-badge {
	padding: 4rpx 14rpx;
	border-radius: 999rpx;
	background: rgba(59, 130, 246, 0.22);
	color: #60A5FA;
	font-size: 21rpx;
	font-weight: 700;
}

.np-set {
	font-size: 23rpx;
	font-weight: 600;
	color: rgba(255, 255, 255, 0.65);
}

.np-name {
	display: block;
	font-size: 32rpx;
	font-weight: 700;
	color: #ffffff;
}

.np-target {
	display: block;
	font-size: 26rpx;
	font-weight: 600;
	color: rgba(255, 255, 255, 0.72);
	margin-top: 6rpx;
}

.rest-footer {
	display: flex;
	align-items: center;
	gap: 16rpx;
}

.btn-secondary {
	flex: 1;
	height: 96rpx;
	border-radius: 24rpx;
	background: rgba(255, 255, 255, 0.1);
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;
	text {
		font-size: 28rpx;
		font-weight: 600;
		color: rgba(255, 255, 255, 0.85);
	}
}

.btn-primary {
	flex: 1.6;
	height: 96rpx;
	border-radius: 24rpx;
	background: linear-gradient(135deg, #2563EB, #3B82F6);
	box-shadow: 0 12rpx 32rpx rgba(37, 99, 235, 0.4);
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;
	text {
		font-size: 28rpx;
		font-weight: 700;
		color: #ffffff;
	}
}
</style>
