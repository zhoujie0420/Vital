<template>
	<view v-if="visible" class="poster-mask" @tap="close">
		<view class="poster-dialog" @tap.stop>
			<view class="poster-head">
				<text class="poster-title">今日三环打卡卡片</text>
				<text class="poster-close" @tap="close">✕</text>
			</view>

			<view class="poster-preview-wrap">
				<image v-if="posterUrl" :src="posterUrl" mode="widthFix" class="poster-img" @tap="previewPoster" />
				<view v-else class="poster-loading">
					<text>正在生成今日三环卡片...</text>
				</view>
			</view>

			<view class="poster-actions">
				<view class="poster-btn secondary" @tap="previewPoster"><text>大图预览</text></view>
				<view class="poster-btn primary" @tap="savePoster"><text>保存卡片</text></view>
			</view>
		</view>

		<!-- #ifndef H5 -->
		<canvas
			canvas-id="vitalDailyRingsCanvas"
			class="offscreen-canvas"
			:style="{ width: canvasW + 'px', height: canvasH + 'px' }"
		/>
		<!-- #endif -->
	</view>
</template>

<script>
import { drawDailyRingsPoster, DAILY_POSTER_WIDTH, DAILY_POSTER_HEIGHT } from '../utils/dailyRingsPoster'

export default {
	name: 'DailyRingsPosterModal',
	props: {
		visible: { type: Boolean, default: false },
		summary: { type: Object, default: null },
		nickname: { type: String, default: '' }
	},
	emits: ['close'],
	data() {
		return {
			posterUrl: '',
			canvasW: DAILY_POSTER_WIDTH,
			canvasH: DAILY_POSTER_HEIGHT
		}
	},
	watch: {
		visible(val) {
			if (val && this.summary) {
				this.posterUrl = ''
				this.$nextTick(() => this.renderPoster())
			}
		}
	},
	methods: {
		close() {
			this.$emit('close')
		},
		renderPoster() {
			if (!this.summary) return
			// #ifdef H5
			try {
				const canvas = document.createElement('canvas')
				canvas.width = DAILY_POSTER_WIDTH
				canvas.height = DAILY_POSTER_HEIGHT
				const ctx = canvas.getContext('2d')
				drawDailyRingsPoster(ctx, this.summary, this.nickname)
				this.posterUrl = canvas.toDataURL('image/png')
			} catch (e) {
				uni.showToast({ title: '卡片生成失败', icon: 'none' })
			}
			// #endif

			// #ifndef H5
			try {
				const ctx = uni.createCanvasContext('vitalDailyRingsCanvas', this)
				drawDailyRingsPoster(ctx, this.summary, this.nickname)
				ctx.draw(false, () => {
					setTimeout(() => {
						uni.canvasToTempFilePath({
							canvasId: 'vitalDailyRingsCanvas',
							width: DAILY_POSTER_WIDTH,
							height: DAILY_POSTER_HEIGHT,
							destWidth: DAILY_POSTER_WIDTH * 2,
							destHeight: DAILY_POSTER_HEIGHT * 2,
							success: (res) => { this.posterUrl = res.tempFilePath },
							fail: () => { uni.showToast({ title: '卡片导出失败', icon: 'none' }) }
						}, this)
					}, 120)
				})
			} catch (e) {
				uni.showToast({ title: '卡片生成失败', icon: 'none' })
			}
			// #endif
		},
		previewPoster() {
			if (!this.posterUrl) return
			// #ifdef H5
			const win = window.open()
			if (win) {
				win.document.write(`<img src="${this.posterUrl}" style="max-width:100%;display:block;margin:0 auto;background:#0B0F17;" />`)
			}
			// #endif
			// #ifndef H5
			uni.previewImage({ urls: [this.posterUrl] })
			// #endif
		},
		savePoster() {
			if (!this.posterUrl) return
			// #ifdef H5
			const a = document.createElement('a')
			a.href = this.posterUrl
			a.download = `vital-daily-rings-${Date.now()}.png`
			a.click()
			uni.showToast({ title: '已开始下载', icon: 'success' })
			// #endif
			// #ifndef H5
			uni.saveImageToPhotosAlbum({
				filePath: this.posterUrl,
				success: () => uni.showToast({ title: '已保存到相册', icon: 'success' }),
				fail: () => uni.showToast({ title: '请授权相册权限或大图长按保存', icon: 'none' })
			})
			// #endif
		}
	}
}
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.poster-mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.72);
	z-index: 999;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 32rpx;
}
.poster-dialog {
	width: 100%;
	max-width: 640rpx;
	background: var(--bg-cell);
	border-radius: 32rpx;
	padding: 28rpx;
}
.poster-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 20rpx;
}
.poster-title { font-size: 32rpx; font-weight: 700; color: var(--label); }
.poster-close { font-size: 32rpx; color: var(--label-3); padding: 4rpx 12rpx; }
.poster-preview-wrap {
	width: 100%;
	min-height: 360rpx;
	border-radius: 24rpx;
	overflow: hidden;
	background: #0B0F17;
	display: flex;
	align-items: center;
	justify-content: center;
}
.poster-img { width: 100%; display: block; }
.poster-loading { color: rgba(255, 255, 255, 0.7); font-size: 26rpx; }
.poster-actions { display: flex; gap: 16rpx; margin-top: 22rpx; }
.poster-btn {
	flex: 1;
	text-align: center;
	padding: 20rpx 0;
	border-radius: 999rpx;
	font-size: 28rpx;
	font-weight: 600;
	&.secondary { background: var(--fill-2); color: var(--label); }
	&.primary { background: var(--accent-fill); color: #ffffff; }
}
.offscreen-canvas {
	position: fixed;
	left: -9999px;
	top: -9999px;
}
</style>
