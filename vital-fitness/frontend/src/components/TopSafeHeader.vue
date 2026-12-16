<template>
	<view class="top-safe-wrap">
		<view
			class="top-safe-header"
			:style="{ paddingTop: statusBarHeight + 'px', height: headerBarHeight + 'px' }"
		>
			<view class="safe-left">
				<text v-if="subtitle" class="safe-subtitle">{{ subtitle }}</text>
				<text class="safe-title" :class="{ compact: !!subtitle }">{{ title }}</text>
			</view>
			<view class="safe-right">
				<slot name="right" />
			</view>
		</view>
		<view class="top-safe-spacer" :style="{ height: (headerBarHeight + extraGap) + 'px' }"></view>
	</view>
</template>

<script>
	export default {
		name: 'TopSafeHeader',
		props: {
			title: { type: String, required: true },
			subtitle: { type: String, default: '' },
			extraGap: { type: Number, default: 10 }
		},
		computed: {
			statusBarHeight() {
				const app = getApp()
				return app.globalData?.statusBarHeight ?? 0
			},
			headerBarHeight() {
				const app = getApp()
				const custom = app.globalData?.customBarHeight || 88
				const minH = this.subtitle ? 58 : 52
				return Math.max(minH, custom)
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.top-safe-wrap {
	width: 100%;
}

.top-safe-header {
	position: fixed;
	top: 0;
	left: 0;
	right: 0;
	z-index: 80;
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
	padding-left: $spacing-lg;
	padding-right: 210rpx;
	background: rgba(242, 242, 247, 0.88);
	backdrop-filter: blur(22px);
	-webkit-backdrop-filter: blur(22px);
	border-bottom: 0.5rpx solid rgba(60, 60, 67, 0.08);
	box-sizing: border-box;
}

@media (prefers-color-scheme: dark) {
	.top-safe-header {
		background: rgba(0, 0, 0, 0.85);
		border-bottom-color: rgba(255, 255, 255, 0.08);
	}
}

/* #ifdef H5 */
.top-safe-header {
	padding-right: $spacing-lg;
}

@media (min-width: 900px) {
	.top-safe-header {
		left: 248px;
		padding-left: 32px;
		padding-right: 32px;
	}
}
/* #endif */

.safe-left {
	display: flex;
	flex-direction: column;
	justify-content: center;
	min-width: 0;
}

.safe-subtitle {
	font-size: 20rpx;
	line-height: 1.15;
	color: $color-label-secondary;
	font-weight: 500;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.safe-title {
	font-size: 38rpx;
	line-height: 1.15;
	font-weight: 700;
	color: $color-label;
	letter-spacing: -0.5rpx;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;

	&.compact {
		font-size: 34rpx;
		margin-top: 2rpx;
	}
}

.safe-right {
	display: flex;
	align-items: center;
	flex-shrink: 0;
}

.top-safe-spacer {
	width: 100%;
	flex-shrink: 0;
}
</style>
