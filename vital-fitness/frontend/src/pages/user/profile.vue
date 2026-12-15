<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="nav-bar">
			<text class="nav-back" @tap="goBack">‹ 返回</text>
			<text class="nav-title">个人资料</text>
			<view class="nav-placeholder"></view>
		</view>

		<view class="card">
			<text class="card-label">昵称</text>
			<view class="input-row">
				<input v-model="form.nickname" placeholder="输入昵称" class="field-input" />
			</view>
		</view>

		<view class="card">
			<text class="card-label">性别</text>
			<view class="segment">
				<text class="segment-item" :class="{ active: form.gender === 1 }" @tap="form.gender = 1">男</text>
				<text class="segment-item" :class="{ active: form.gender === 2 }" @tap="form.gender = 2">女</text>
				<text class="segment-item" :class="{ active: form.gender === 0 }" @tap="form.gender = 0">保密</text>
			</view>
		</view>

		<view class="card">
			<text class="card-label">身高</text>
			<view class="input-row">
				<input v-model="form.height" type="digit" placeholder="输入身高" class="field-input" />
				<text class="input-suffix">cm</text>
			</view>
		</view>

		<view class="card">
			<text class="card-label">当前体重</text>
			<view class="input-row">
				<input v-model="form.weight" type="digit" placeholder="输入体重" class="field-input" />
				<text class="input-suffix">kg</text>
			</view>
		</view>

		<view class="card">
			<text class="card-label">目标体重</text>
			<view class="input-row">
				<input v-model="form.target_weight" type="digit" placeholder="例如 65（选填）" class="field-input" />
				<text class="input-suffix">kg</text>
			</view>
		</view>

		<view class="card">
			<view class="card-label-row">
				<text class="card-label">每周训练目标</text>
				<text class="card-tip">驱动首页训练圆环与周报达标</text>
			</view>
			<view class="goal-chips">
				<text
					v-for="n in [2, 3, 4, 5, 6, 7]"
					:key="n"
					class="goal-chip"
					:class="{ active: Number(form.weekly_workout_goal) === n }"
					@tap="form.weekly_workout_goal = n"
				>{{ n }} 场</text>
			</view>
			<view class="input-row">
				<input v-model="form.weekly_workout_goal" type="number" placeholder="1 - 14" class="field-input" />
				<text class="input-suffix">场 / 周</text>
			</view>
		</view>

		<view class="card">
			<view class="card-label-row">
				<text class="card-label">每日饮水目标</text>
				<text class="recommend-chip" @tap="applyRecommendedWater">按体重推荐 ({{ recommendedWater }}ml)</text>
			</view>
			<view class="input-row">
				<input v-model="form.daily_water_goal" type="number" placeholder="500 - 6000" class="field-input" />
				<text class="input-suffix">ml / 天</text>
			</view>
		</view>

		<view class="bottom-action">
			<view class="save-btn" :class="{ loading: saving }" @tap="save">
				<text>{{ saving ? '保存中...' : '保存' }}</text>
			</view>
		</view>
	</view>
</template>

<script>
	import { getProfile, updateProfile } from '../../api/user'
	import { useUserStore } from '../../store'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'

	export default {
		data() {
			return {
				saving: false,
				form: {
					nickname: '',
					gender: 0,
					height: '',
					weight: '',
					target_weight: '',
					weekly_workout_goal: 4,
					daily_water_goal: 2000
				}
			}
		},
		computed: {
			topPadding() {
				const app = getApp()
				return (app.globalData?.customBarHeight || 88) + 8
			},
			recommendedWater() {
				const w = parseFloat(this.form.weight)
				if (!w || w <= 0) return 2000
				return Math.max(1500, Math.min(4500, Math.round((w * 35) / 50) * 50))
			}
		},
		onLoad() {
			if (!checkLoggedIn()) {
				requireLogin()
				return
			}
			this.loadProfile()
		},
		methods: {
			goBack() { uni.navigateBack() },
			applyRecommendedWater() {
				this.form.daily_water_goal = this.recommendedWater
				uni.showToast({ title: `已设为 ${this.recommendedWater}ml`, icon: 'none' })
			},
			async loadProfile() {
				try {
					const res = await getProfile()
					const d = res.data || {}
					this.form.nickname = d.nickname || ''
					this.form.gender = d.gender || 0
					this.form.height = d.height || ''
					this.form.weight = d.weight || ''
					this.form.target_weight = d.target_weight || ''
					this.form.weekly_workout_goal = d.weekly_workout_goal || 4
					this.form.daily_water_goal = d.daily_water_goal || (d.weight > 0 ? Math.round((d.weight * 35) / 50) * 50 : 2000)
				} catch (e) {}
			},
			async save() {
				if (!checkLoggedIn()) { requireLogin(); return }
				const weeklyGoal = Math.max(1, Math.min(14, parseInt(this.form.weekly_workout_goal, 10) || 4))
				const waterGoal = Math.max(500, Math.min(6000, parseInt(this.form.daily_water_goal, 10) || 2000))
				this.saving = true
				try {
					await updateProfile({
						nickname: this.form.nickname,
						gender: this.form.gender,
						height: parseFloat(this.form.height) || 0,
						weight: parseFloat(this.form.weight) || 0,
						target_weight: parseFloat(this.form.target_weight) || 0,
						weekly_workout_goal: weeklyGoal,
						daily_water_goal: waterGoal
					})
					const userStore = useUserStore()
					const updated = {
						...userStore.userInfo,
						nickname: this.form.nickname,
						gender: this.form.gender,
						height: parseFloat(this.form.height) || 0,
						weight: parseFloat(this.form.weight) || 0,
						target_weight: parseFloat(this.form.target_weight) || 0,
						weekly_workout_goal: weeklyGoal,
						daily_water_goal: waterGoal
					}
					userStore.userInfo = updated
					uni.setStorageSync('userInfo', JSON.stringify(updated))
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
	padding-bottom: 160rpx;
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

.card-label-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: $spacing-sm;
	.card-label { margin-bottom: 0; }
	.card-tip { font-size: $font-caption1; color: var(--label-2); }
	.recommend-chip {
		padding: 6rpx 16rpx;
		border-radius: 999rpx;
		background: var(--accent-tint);
		color: var(--accent-text);
		font-size: $font-caption1;
		font-weight: 600;
	}
}

.goal-chips {
	display: flex;
	flex-wrap: wrap;
	gap: 12rpx;
	margin-bottom: $spacing-sm;
}

.goal-chip {
	padding: 10rpx 20rpx;
	border-radius: 999rpx;
	background: var(--fill-2);
	color: var(--label-2);
	font-size: $font-footnote;
	font-weight: 600;
	&.active {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.input-row {
	@include input-field;
	.field-input { flex: 1; font-size: $font-body; color: $color-label; }
	.input-suffix { font-size: $font-subhead; color: $color-label-quaternary; }
}

.segment { @include segment-control; }

.bottom-action {
	@include bottom-action-bar;
	.save-btn { @include primary-button; }
}
</style>
