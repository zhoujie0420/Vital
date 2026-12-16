<template>
	<view v-if="visible && exercise" class="tut-mask" @tap="handleClose">
		<view class="tut-sheet" @tap.stop>
			<view class="sheet-handle"></view>
			<view class="tut-head">
				<view class="tut-title-block">
					<text class="tut-title">{{ exercise.name }}</text>
					<view class="tut-meta-tags">
						<text class="meta-pill cat">{{ exercise.category || '力量' }}</text>
						<text v-if="exercise.equipment" class="meta-pill">{{ exercise.equipment }}</text>
						<text v-if="exercise.difficulty" class="meta-pill diff" :class="difficultyCls">{{ exercise.difficulty }}</text>
					</view>
				</view>
				<text class="tut-close" @tap="handleClose">关闭</text>
			</view>

			<scroll-view scroll-y class="tut-scroll">
				<!-- 1. 教学视频区（有直链 MP4 时内嵌播放，否则展示交互式动态节拍示范台） -->
				<view v-if="effectiveVideoUrl" class="video-stage">
					<video
						:src="effectiveVideoUrl"
						class="tut-video"
						controls
						autoplay
						loop
						muted
						object-fit="contain"
					/>
					<view class="video-bar">
						<text class="video-tag">已加载动作示范视频</text>
						<text v-if="customVideoUrl" class="video-clear" @tap="clearCustomVideo">移除自定义链接</text>
					</view>
				</view>

				<!-- 动态节拍示范与肌群聚焦舞台 -->
				<view class="demo-stage">
					<view class="demo-top">
						<view>
							<text class="demo-eyebrow">动态发力节拍器</text>
							<text class="demo-tempo tabular-nums">推荐节奏 {{ exercise.tempo || '2-1-1-0' }}</text>
						</view>
						<view class="demo-play-btn" :class="{ playing: tempoRunning }" @tap="toggleTempoDemo">
							<AppleIcon :name="tempoRunning ? 'pause' : 'play'" color="#ffffff" :size="24" />
							<text>{{ tempoRunning ? '暂停示范' : '跟练节奏' }}</text>
						</view>
					</view>

					<!-- 实时动作阶段指示器 -->
					<view class="phase-stage">
						<view class="phase-orb" :class="currentPhase.key">
							<text class="phase-orb-label">{{ currentPhase.label }}</text>
							<text class="phase-orb-sec tabular-nums">{{ tempoRunning ? (phaseCountdown + 's') : currentPhase.hint }}</text>
						</view>
						<view class="phase-steps">
							<view
								v-for="(ph, idx) in tempoPhases"
								:key="ph.key"
								class="phase-pill"
								:class="{ active: tempoRunning && phaseIdx === idx }"
							>
								<text class="pp-name">{{ ph.label }}</text>
								<text class="pp-sec tabular-nums">{{ ph.seconds }}s</text>
							</view>
						</view>
					</view>

					<!-- 目标肌群映射 -->
					<view class="muscle-map">
						<view class="mm-row">
							<text class="mm-badge primary">主练</text>
							<text class="mm-text">{{ exercise.primary_muscle || (exercise.category + '核心肌群') }}</text>
						</view>
						<view v-if="exercise.secondary_muscles" class="mm-row">
							<text class="mm-badge secondary">协同</text>
							<text class="mm-text">{{ exercise.secondary_muscles }}</text>
						</view>
					</view>
				</view>

				<!-- 一键观看真人教学视频入口 -->
				<view class="video-search-card">
					<view class="vs-left">
						<text class="vs-title">观看真人高清动作示范</text>
						<text class="vs-sub">直达「{{ exercise.name }} 标准动作教学」视频教程</text>
					</view>
					<view class="vs-actions">
						<view class="vs-btn primary" @tap="openCoachVideo">
							<AppleIcon name="play" color="#ffffff" :size="22" />
							<text>{{ isH5 ? 'B站教学' : '复制搜视频号' }}</text>
						</view>
						<text class="vs-link-toggle" @tap="showBindVideo = !showBindVideo">
							{{ showBindVideo ? '收起' : '自绑MP4' }}
						</text>
					</view>
				</view>

				<!-- 可选：用户自定义绑定直链 MP4 教学视频 -->
				<view v-if="showBindVideo" class="bind-video-box">
					<text class="bv-hint">粘贴可访问的 MP4 视频直链，绑定后每次训练均可页内循环播放：</text>
					<view class="bv-row">
						<input
							v-model="videoUrlInput"
							class="bv-input"
							placeholder="https://.../demo.mp4"
						/>
						<view class="bv-save" @tap="saveCustomVideo"><text>绑定</text></view>
					</view>
				</view>

				<!-- 2. 标准动作步骤 -->
				<view class="coach-card">
					<text class="coach-section-title">标准动作步骤</text>
					<view class="steps-list">
						<view v-for="(step, idx) in parsedSteps" :key="idx" class="step-item">
							<view class="step-num tabular-nums"><text>{{ idx + 1 }}</text></view>
							<text class="step-text">{{ step }}</text>
						</view>
					</view>
				</view>

				<!-- 3. 呼吸与节奏要点 -->
				<view v-if="exercise.breathing_cue" class="coach-card cue-breath">
					<text class="coach-section-title">呼吸与发力节奏</text>
					<text class="coach-body">{{ exercise.breathing_cue }}</text>
				</view>

				<!-- 4. 常见错误避坑 -->
				<view v-if="exercise.common_mistakes" class="coach-card cue-warn">
					<text class="coach-section-title warn">常见错误与避坑</text>
					<text class="coach-body">{{ exercise.common_mistakes }}</text>
				</view>

				<view v-if="exercise.description" class="desc-foot">
					<text>{{ exercise.description }}</text>
				</view>
			</scroll-view>
		</view>
	</view>
</template>

<script setup>
	import { ref, computed, watch, onUnmounted } from 'vue'
	import AppleIcon from './AppleIcon.vue'

	const CUSTOM_VIDEO_STORAGE_KEY = 'vital_custom_exercise_videos_v1'

	const props = defineProps({
		visible: { type: Boolean, default: false },
		exercise: { type: Object, default: null }
	})

	const emit = defineEmits(['close'])

	let isH5 = false
	// #ifdef H5
	isH5 = true
	// #endif

	const tempoRunning = ref(false)
	const phaseIdx = ref(0)
	const phaseCountdown = ref(2)
	let tempoTimer = null

	const showBindVideo = ref(false)
	const videoUrlInput = ref('')
	const customVideoUrl = ref('')

	const loadCustomVideoMap = () => {
		try {
			const raw = uni.getStorageSync(CUSTOM_VIDEO_STORAGE_KEY)
			if (!raw) return {}
			const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
			return parsed && typeof parsed === 'object' ? parsed : {}
		} catch (e) {
			return {}
		}
	}

	const syncCustomVideo = () => {
		const id = props.exercise?.id
		if (!id) {
			customVideoUrl.value = ''
			videoUrlInput.value = ''
			return
		}
		const map = loadCustomVideoMap()
		customVideoUrl.value = map[String(id)] || ''
		videoUrlInput.value = customVideoUrl.value
	}

	const effectiveVideoUrl = computed(() => {
		return customVideoUrl.value || props.exercise?.video_url || ''
	})

	const difficultyCls = computed(() => {
		const d = props.exercise?.difficulty || ''
		if (d === '高手') return 'hard'
		if (d === '进阶') return 'mid'
		return 'easy'
	})

	// 解析如 "3-1-1-0" 节奏串为动态演示阶段
	const tempoPhases = computed(() => {
		const raw = String(props.exercise?.tempo || '')
		const m = raw.match(/^(\d+)-(\d+)-(\d+)-(\d+)$/)
		if (m) {
			const ecc = Math.max(1, parseInt(m[1], 10))
			const bot = parseInt(m[2], 10)
			const con = Math.max(1, parseInt(m[3], 10))
			const top = parseInt(m[4], 10)
			const list = [{ key: 'ecc', label: '离心下放', hint: `控制 ${ecc} 秒`, seconds: ecc }]
			if (bot > 0) list.push({ key: 'pause', label: '底端控停', hint: `停顿 ${bot} 秒`, seconds: bot })
			list.push({ key: 'con', label: '向心发力', hint: `发力 ${con} 秒`, seconds: con })
			if (top > 0) list.push({ key: 'top', label: '顶峰挤压', hint: `顶峰 ${top} 秒`, seconds: top })
			return list
		}
		return [
			{ key: 'ecc', label: '吸气准备', hint: '稳定核心', seconds: 2 },
			{ key: 'con', label: '呼气发力', hint: '保持节奏', seconds: 2 }
		]
	})

	const currentPhase = computed(() => {
		const list = tempoPhases.value
		return list[phaseIdx.value % list.length] || list[0]
	})

	const parsedSteps = computed(() => {
		const raw = String(props.exercise?.tutorial_steps || '').trim()
		if (!raw) {
			return [
				'调整安全重量并稳定核心与身体姿态，保持脊柱中立',
				'离心阶段控制 2–3 秒缓慢下放，充分感受目标肌群拉伸',
				'向心发力吐气推起或拉起，顶峰停顿 1 秒强化收缩感'
			]
		}
		return raw
			.split('\n')
			.map(s => s.replace(/^\d+[\.、\s]+/, '').trim())
			.filter(Boolean)
	})

	const stopTempoDemo = () => {
		if (tempoTimer) {
			clearInterval(tempoTimer)
			tempoTimer = null
		}
		tempoRunning.value = false
		phaseIdx.value = 0
	}

	const toggleTempoDemo = () => {
		if (tempoRunning.value) {
			stopTempoDemo()
			return
		}
		const list = tempoPhases.value
		if (!list.length) return
		tempoRunning.value = true
		phaseIdx.value = 0
		phaseCountdown.value = list[0].seconds
		tempoTimer = setInterval(() => {
			if (phaseCountdown.value > 1) {
				phaseCountdown.value--
			} else {
				phaseIdx.value = (phaseIdx.value + 1) % list.length
				phaseCountdown.value = list[phaseIdx.value].seconds
				try {
					if (typeof uni.vibrateShort === 'function') uni.vibrateShort({ type: 'light' })
				} catch (e) {}
			}
		}, 1000)
	}

	const openCoachVideo = () => {
		const name = props.exercise?.name || '健身动作'
		const kw = `${name} 标准动作教学`
		// #ifdef H5
		const url = `https://search.bilibili.com/all?keyword=${encodeURIComponent(kw)}`
		window.open(url, '_blank')
		return
		// #endif
		// #ifndef H5
		uni.setClipboardData({
			data: kw,
			success: () => {
				uni.showModal({
					title: '已复制教学搜索词',
					content: `已复制「${kw}」。打开微信「视频号」或「搜一搜」粘贴搜索，即可观看真人高清动作示范。`,
					showCancel: false,
					confirmText: '知道了'
				})
			}
		})
		// #endif
	}

	const saveCustomVideo = () => {
		const url = (videoUrlInput.value || '').trim()
		if (!/^https?:\/\/.+/i.test(url)) {
			uni.showToast({ title: '请输入有效的 http/https 视频链接', icon: 'none' })
			return
		}
		const id = props.exercise?.id
		if (!id) return
		const map = loadCustomVideoMap()
		map[String(id)] = url
		try {
			uni.setStorageSync(CUSTOM_VIDEO_STORAGE_KEY, JSON.stringify(map))
		} catch (e) {}
		customVideoUrl.value = url
		showBindVideo.value = false
		uni.showToast({ title: '已绑定教学视频', icon: 'success' })
	}

	const clearCustomVideo = () => {
		const id = props.exercise?.id
		if (!id) return
		const map = loadCustomVideoMap()
		delete map[String(id)]
		try {
			uni.setStorageSync(CUSTOM_VIDEO_STORAGE_KEY, JSON.stringify(map))
		} catch (e) {}
		customVideoUrl.value = ''
		videoUrlInput.value = ''
		uni.showToast({ title: '已移除自定义视频', icon: 'none' })
	}

	const handleClose = () => {
		stopTempoDemo()
		emit('close')
	}

	watch(() => [props.visible, props.exercise?.id], ([vis]) => {
		stopTempoDemo()
		showBindVideo.value = false
		if (vis) {
			syncCustomVideo()
		}
	})

	onUnmounted(() => {
		stopTempoDemo()
	})
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.tut-mask {
	position: fixed;
	inset: 0;
	z-index: 1600;
	background: rgba(0, 0, 0, 0.52);
	display: flex;
	align-items: flex-end;
	justify-content: center;
}

.tut-sheet {
	width: 100%;
	max-height: 86vh;
	background: $color-bg-elevated;
	border-radius: 32rpx 32rpx 0 0;
	padding: 16rpx $spacing-xl calc(32rpx + env(safe-area-inset-bottom));
	display: flex;
	flex-direction: column;
	box-sizing: border-box;
}

.sheet-handle {
	width: 72rpx;
	height: 8rpx;
	border-radius: 999rpx;
	background: $color-separator-opaque;
	margin: 0 auto 14rpx;
}

.tut-head {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: 16rpx;
	margin-bottom: 16rpx;
}

.tut-title-block {
	flex: 1;
	min-width: 0;
}

.tut-title {
	display: block;
	font-size: 36rpx;
	font-weight: 800;
	color: $color-label;
}

.tut-meta-tags {
	display: flex;
	flex-wrap: wrap;
	gap: 8rpx;
	margin-top: 8rpx;
}

.meta-pill {
	padding: 4rpx 14rpx;
	border-radius: 999rpx;
	background: $color-fill;
	color: $color-label-secondary;
	font-size: 21rpx;
	font-weight: 600;
	&.cat {
		background: var(--accent-tint);
		color: var(--accent-text);
	}
	&.easy { background: var(--green-tint); color: $color-green; }
	&.mid { background: var(--orange-tint); color: var(--orange); }
	&.hard { background: var(--red-tint); color: $color-red; }
}

.tut-close {
	font-size: $font-subhead;
	font-weight: 600;
	color: var(--accent-text);
	padding: 6rpx 10rpx;
	flex-shrink: 0;
}

.tut-scroll {
	max-height: 70vh;
}

.video-stage {
	border-radius: 22rpx;
	overflow: hidden;
	background: #0A0D14;
	margin-bottom: 16rpx;
}

.tut-video {
	width: 100%;
	height: 360rpx;
	display: block;
}

.video-bar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: 12rpx 18rpx;
	.video-tag { font-size: 22rpx; color: #93C5FD; font-weight: 600; }
	.video-clear { font-size: 22rpx; color: #FCA5A5; font-weight: 600; }
}

.demo-stage {
	background: #0F141F;
	border-radius: 24rpx;
	padding: 22rpx;
	margin-bottom: 16rpx;
	color: #F8FAFC;
}

.demo-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: 18rpx;
}

.demo-eyebrow {
	display: block;
	font-size: 21rpx;
	color: #94A3B8;
	font-weight: 600;
}

.demo-tempo {
	display: block;
	font-size: 28rpx;
	font-weight: 700;
	color: #FFFFFF;
	margin-top: 2rpx;
}

.demo-play-btn {
	display: inline-flex;
	align-items: center;
	gap: 8rpx;
	padding: 12rpx 22rpx;
	border-radius: 999rpx;
	background: linear-gradient(135deg, #2563EB, #3B82F6);
	@include press-effect;
	&.playing {
		background: linear-gradient(135deg, #F59E0B, #EA580C);
	}
	text {
		font-size: 24rpx;
		font-weight: 700;
		color: #ffffff;
	}
}

.phase-stage {
	display: flex;
	align-items: center;
	gap: 20rpx;
	margin-bottom: 18rpx;
}

.phase-orb {
	width: 156rpx;
	height: 156rpx;
	border-radius: 50%;
	flex-shrink: 0;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	background: radial-gradient(circle at 30% 30%, #3B82F6, #1E3A8A);
	box-shadow: 0 0 28rpx rgba(59, 130, 246, 0.45);
	transition: all 0.25s ease;

	&.pause {
		background: radial-gradient(circle at 30% 30%, #F59E0B, #92400E);
		box-shadow: 0 0 28rpx rgba(245, 158, 11, 0.45);
		transform: scale(0.95);
	}
	&.con {
		background: radial-gradient(circle at 30% 30%, #22C55E, #14532D);
		box-shadow: 0 0 32rpx rgba(34, 197, 94, 0.5);
		transform: scale(1.05);
	}
	&.top {
		background: radial-gradient(circle at 30% 30%, #A855F7, #581C87);
		box-shadow: 0 0 28rpx rgba(168, 85, 247, 0.45);
	}
}

.phase-orb-label {
	font-size: 24rpx;
	font-weight: 700;
	color: #ffffff;
}

.phase-orb-sec {
	font-size: 28rpx;
	font-weight: 800;
	color: rgba(255, 255, 255, 0.92);
	margin-top: 4rpx;
}

.phase-steps {
	flex: 1;
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 10rpx;
}

.phase-pill {
	background: rgba(255, 255, 255, 0.07);
	border: 1.5rpx solid transparent;
	border-radius: 14rpx;
	padding: 12rpx 14rpx;
	&.active {
		background: rgba(59, 130, 246, 0.24);
		border-color: #60A5FA;
		.pp-name, .pp-sec { color: #ffffff; }
	}
}

.pp-name {
	display: block;
	font-size: 22rpx;
	font-weight: 600;
	color: #CBD5E1;
}

.pp-sec {
	display: block;
	font-size: 20rpx;
	color: #94A3B8;
	margin-top: 2rpx;
}

.muscle-map {
	border-top: 1rpx solid rgba(255, 255, 255, 0.1);
	padding-top: 14rpx;
	display: flex;
	flex-direction: column;
	gap: 8rpx;
}

.mm-row {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.mm-badge {
	padding: 2rpx 12rpx;
	border-radius: 8rpx;
	font-size: 20rpx;
	font-weight: 700;
	flex-shrink: 0;
	&.primary { background: rgba(59, 130, 246, 0.28); color: #93C5FD; }
	&.secondary { background: rgba(255, 255, 255, 0.12); color: #CBD5E1; }
}

.mm-text {
	font-size: 23rpx;
	color: #E2E8F0;
	font-weight: 500;
}

.video-search-card {
	background: var(--fill-1);
	border-radius: 20rpx;
	padding: 18rpx 20rpx;
	margin-bottom: 14rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 14rpx;
}

.vs-left {
	flex: 1;
	min-width: 0;
}

.vs-title {
	display: block;
	font-size: 26rpx;
	font-weight: 700;
	color: $color-label;
}

.vs-sub {
	display: block;
	font-size: 21rpx;
	color: $color-label-tertiary;
	margin-top: 4rpx;
}

.vs-actions {
	display: flex;
	flex-direction: column;
	align-items: flex-end;
	gap: 8rpx;
	flex-shrink: 0;
}

.vs-btn {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 10rpx 20rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	@include press-effect;
	text { font-size: 22rpx; font-weight: 700; color: #ffffff; }
}

.vs-link-toggle {
	font-size: 21rpx;
	color: var(--accent-text);
	font-weight: 600;
}

.bind-video-box {
	background: var(--fill-1);
	border-radius: 18rpx;
	padding: 16rpx 18rpx;
	margin-bottom: 14rpx;
}

.bv-hint {
	display: block;
	font-size: 21rpx;
	color: $color-label-secondary;
	margin-bottom: 10rpx;
}

.bv-row {
	display: flex;
	gap: 10rpx;
}

.bv-input {
	flex: 1;
	height: 68rpx;
	padding: 0 16rpx;
	border-radius: 12rpx;
	background: $color-bg-elevated;
	font-size: 24rpx;
	color: $color-label;
}

.bv-save {
	padding: 0 24rpx;
	height: 68rpx;
	border-radius: 12rpx;
	background: var(--accent-fill);
	display: flex;
	align-items: center;
	justify-content: center;
	text { font-size: 24rpx; font-weight: 700; color: #ffffff; }
}

.coach-card {
	background: var(--fill-1);
	border-radius: 20rpx;
	padding: 20rpx;
	margin-bottom: 14rpx;
	&.cue-breath {
		background: var(--accent-tint);
	}
	&.cue-warn {
		background: var(--orange-tint);
	}
}

.coach-section-title {
	display: block;
	font-size: 25rpx;
	font-weight: 700;
	color: $color-label;
	margin-bottom: 12rpx;
	&.warn { color: var(--orange); }
}

.steps-list {
	display: flex;
	flex-direction: column;
	gap: 12rpx;
}

.step-item {
	display: flex;
	align-items: flex-start;
	gap: 12rpx;
}

.step-num {
	width: 36rpx;
	height: 36rpx;
	border-radius: 50%;
	background: var(--accent-fill);
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	margin-top: 2rpx;
	text { font-size: 20rpx; font-weight: 700; color: #ffffff; }
}

.step-text {
	flex: 1;
	font-size: 25rpx;
	color: $color-label;
	line-height: 1.5;
}

.coach-body {
	display: block;
	font-size: 24rpx;
	color: $color-label;
	line-height: 1.55;
}

.desc-foot {
	padding: 6rpx 8rpx 18rpx;
	text { font-size: 22rpx; color: $color-label-tertiary; line-height: 1.45; }
}
</style>
