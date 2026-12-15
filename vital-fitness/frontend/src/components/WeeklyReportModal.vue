<template>
	<view v-if="visible" class="poster-mask" @tap="close">
		<view class="poster-dialog" @tap.stop>
			<view class="poster-head">
				<text class="poster-title">每周健身复盘海报</text>
				<text class="poster-close" @tap="close">✕</text>
			</view>

			<view class="poster-preview-wrap">
				<image v-if="posterUrl" :src="posterUrl" mode="widthFix" class="poster-img" @tap="previewPoster" />
				<view v-else class="poster-loading">
					<text>正在生成本周复盘海报...</text>
				</view>
			</view>

			<view class="poster-actions">
				<view class="poster-btn secondary" @tap="previewPoster"><text>大图预览</text></view>
				<view class="poster-btn primary" @tap="savePoster"><text>保存海报</text></view>
			</view>
		</view>

		<!-- 小程序离屏绘制画布 -->
		<!-- #ifndef H5 -->
		<canvas
			canvas-id="vitalWeeklyPosterCanvas"
			class="offscreen-canvas"
			:style="{ width: canvasW + 'px', height: canvasH + 'px' }"
		/>
		<!-- #endif -->
	</view>
</template>

<script>
import { drawWeeklyReportPoster, WEEKLY_POSTER_WIDTH, WEEKLY_POSTER_HEIGHT } from '../utils/weeklyReportPoster'

export default {
	name: 'WeeklyReportModal',
	props: {
		visible: { type: Boolean, default: false },
		report: { type: Object, default: null },
		nickname: { type: String, default: '' }
	},
	emits: ['close'],
	data() {
		return {
			posterUrl: '',
			canvasW: WEEKLY_POSTER_WIDTH,
			canvasH: WEEKLY_POSTER_HEIGHT
		}
	},
	watch: {
		visible(val) {
			if (val && this.report) {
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
			if (!this.report) return
			// #ifdef H5
			try {
				const canvas = document.createElement('canvas')
				canvas.width = WEEKLY_POSTER_WIDTH
				canvas.height = WEEKLY_POSTER_HEIGHT
				const ctx = canvas.getContext('2d')
				drawWeeklyReportPoster(ctx, this.report, this.nickname)
				this.posterUrl = canvas.toDataURL('image/png')
			} catch (e) {
				uni.showToast({ title: '周报海报生成失败', icon: 'none' })
			}
			// #endif

			// #ifndef H5
			try {
				const ctx = uni.createCanvasContext('vitalWeeklyPosterCanvas', this)
				drawWeeklyReportPoster(ctx, this.report, this.nickname)
				ctx.draw(false, () => {
					setTimeout(() => {
						uni.canvasToTempFilePath({
							canvasId: 'vitalWeeklyPosterCanvas',
							width: WEEKLY_POSTER_WIDTH,
							height: WEEKLY_POSTER_HEIGHT,
							destWidth: WEEKLY_POSTER_WIDTH * 2,
							destHeight: WEEKLY_POSTER_HEIGHT * 2,
							success: (res) => {
								this.posterUrl = res.tempFilePath
							},
							fail: () => {
								uni.showToast({ title: '周报海报导出失败', icon: 'none' })
							}
						}, this)
					}, 120)
				})
			} catch (e) {
				uni.showToast({ title: '周报海报生成失败', icon: 'none' })
			}
			// #endif
		},
		previewPoster() {
			if (!this.posterUrl) return
			// #ifdef H5
			const win = window.open()
			if (win) {
				win.document.write(`<img src="${this.posterUrl}" style="max-width:100%;display:block;margin:0 auto;background:#090B10;" />`)
			}
			// #endif
			// #ifndef H5
			uni.previewImage({ urls: [this.posterUrl], current: this.posterUrl })
			// #endif
		},
		savePoster() {
			if (!this.posterUrl) return
			// #ifdef H5
			const link = document.createElement('a')
			const date = this.report?.week_start || 'weekly'
			link.download = `vital-weekly-report-${date}.png`
			link.href = this.posterUrl
			link.click()
			uni.showToast({ title: '已开始下载周报海报', icon: 'success' })
			// #endif

			// #ifndef H5
			uni.saveImageToPhotosAlbum({
				filePath: this.posterUrl,
				success: () => {
					uni.showToast({ title: '已保存到相册', icon: 'success' })
				},
				fail: () => {
					uni.previewImage({ urls: [this.posterUrl], current: this.posterUrl })
					uni.showToast({ title: '可长按图片保存或转发', icon: 'none' })
				}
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
	background: rgba(0, 0, 0, 0.65);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 1200;
	padding: $spacing-lg;
}

.poster-dialog {
	width: 100%;
	max-width: 640rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-lg;
	max-height: 90vh;
	display: flex;
	flex-direction: column;
}

.poster-head {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;
}

.poster-title {
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.poster-close {
	font-size: 32rpx;
	color: $color-label-quaternary;
	padding: 8rpx 12rpx;
}

.poster-preview-wrap {
	width: 100%;
	max-height: 64vh;
	overflow-y: auto;
	border-radius: $radius-lg;
	background: #0C1224;
	margin-bottom: $spacing-md;
}

.poster-img {
	width: 100%;
	display: block;
	border-radius: $radius-lg;
}

.poster-loading {
	height: 420rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	text {
		font-size: $font-subhead;
		color: rgba(255, 255, 255, 0.7);
	}
}

.poster-actions {
	display: flex;
	gap: $spacing-sm;
}

.poster-btn {
	flex: 1;
	height: 84rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;
	@include press-effect;

	&.secondary {
		background: $color-fill;
		color: $color-label;
	}
	&.primary {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.offscreen-canvas {
	position: fixed;
	left: -9999px;
	top: -9999px;
	opacity: 0;
	pointer-events: none;
}
</style>
