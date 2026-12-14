<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="page-header">
			<text class="page-title">训练记录</text>
			<text class="header-action" @tap="addWorkout">+ 记录</text>
		</view>

		<!-- 分类筛选 -->
		<scroll-view scroll-x class="filter-scroll" :show-scrollbar="false">
			<view class="filter-bar">
				<text v-for="(tab, index) in tabList" :key="index" class="filter-pill"
					:class="{ active: currentTab === index }" @tap="changeTab(index)">
					{{ tab.name }}
				</text>
			</view>
		</scroll-view>

		<!-- 骨架屏 -->
		<view v-if="loading && workoutList.length === 0" class="skeleton-list">
			<view v-for="i in 3" :key="i" class="skeleton-card">
				<view class="skeleton-header">
					<view class="skeleton-line skeleton-title"></view>
					<view class="skeleton-line skeleton-meta"></view>
				</view>
				<view class="skeleton-tags">
					<view class="skeleton-tag" v-for="j in 3" :key="j"></view>
				</view>
			</view>
		</view>

		<!-- 按天分组 -->
		<view class="day-list" v-else>
			<view v-for="(day, i) in groupedDays" :key="i" class="day-card" @tap="goToDetail(day.date)">
				<view class="day-header">
					<view class="day-date-wrap">
						<text class="day-label">{{ day.label }}</text>
						<text class="day-date">{{ day.dateStr }}</text>
					</view>
					<view class="day-meta">
						<text class="day-count">{{ day.workouts.length }} 个动作</text>
						<text class="sf-chevron">›</text>
					</view>
				</view>
				<view class="day-tags">
					<text v-for="(w, j) in day.workouts.slice(0, 4)" :key="j" class="exercise-tag">
						{{ w.exercise.name }}
					</text>
					<text v-if="day.workouts.length > 4" class="exercise-more">+{{ day.workouts.length - 4 }}</text>
				</view>
			</view>
		</view>

		<!-- 空状态 -->
		<view v-if="!loading && groupedDays.length === 0" class="empty">
			<view class="empty-icon">
				<AppleIcon name="dumbbell" color="#8E8E93" :size="48" />
			</view>
			<text class="empty-title">{{ isGuest ? '登录后开始记录' : '暂无训练记录' }}</text>
			<text class="empty-desc">{{ isGuest ? '登录同步训练数据，追踪进步' : '记录每一次训练，见证你的进步' }}</text>
			<view class="empty-btn" @tap="addWorkout">
				<text>{{ isGuest ? '去登录' : '开始记录' }}</text>
			</view>
		</view>
	</view>
</template>

<script>
	import { getWorkouts } from '../../api/workout'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import AppleIcon from '../../components/AppleIcon.vue'

	export default {
		components: { AppleIcon },
		data() {
			return {
				tabList: [
					{ name: '全部' }, { name: '胸部' }, { name: '背部' },
					{ name: '腿部' }, { name: '肩部' }, { name: '手臂' }, { name: '核心' }
				],
				currentTab: 0,
				workoutList: [],
				page: 1,
				pageSize: 20,
				total: 0,
				loading: false
			}
		},
		onShow() { this.refresh() },
		onPullDownRefresh() { this.refresh().then(() => uni.stopPullDownRefresh()) },
		onReachBottom() { this.loadMore() },
		computed: {
			topPadding() {
				const app = getApp()
				return (app.globalData?.customBarHeight || 88) + 8
			},
			groupedDays() {
				const map = {}
				this.workoutList.forEach(w => {
					const d = new Date(w.workout_date)
					const key = d.toISOString().split('T')[0]
					if (!map[key]) map[key] = { date: key, workouts: [] }
					map[key].workouts.push(w)
				})
				return Object.values(map).sort((a, b) => b.date.localeCompare(a.date)).map(day => {
					const d = new Date(day.date + 'T00:00:00')
					const today = new Date()
					const yesterday = new Date(today)
					yesterday.setDate(yesterday.getDate() - 1)
					let label = ''
					if (d.toDateString() === today.toDateString()) label = '今天'
					else if (d.toDateString() === yesterday.toDateString()) label = '昨天'
					else label = (d.getMonth() + 1) + '月' + d.getDate() + '日'
					return {
						...day,
						label,
						dateStr: d.getFullYear() + '.' + (d.getMonth()+1) + '.' + d.getDate()
					}
				})
			},
			isGuest() { return !checkLoggedIn() }
		},
		methods: {
			changeTab(index) {
				this.currentTab = index
				this.refresh()
			},
			async refresh() {
				this.page = 1
				this.workoutList = []
				await this.loadWorkouts()
			},
			async loadMore() {
				if (this.loading || this.workoutList.length >= this.total) return
				this.page++
				await this.loadWorkouts()
			},
			async loadWorkouts() {
				if (this.loading) return
				if (!checkLoggedIn()) { this.loading = false; return }
				this.loading = true
				try {
					const category = this.tabList[this.currentTab].name
					const res = await getWorkouts({
						category: category === '全部' ? '' : category,
						page: this.page, page_size: this.pageSize
					})
					const list = res.data || []
					if (this.page === 1) {
						this.workoutList = list
					} else {
						this.workoutList = [...this.workoutList, ...list]
					}
					this.total = res.total || 0
				} catch (e) {}
				this.loading = false
			},
			addWorkout() {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/workout/add' })
			},
			goToDetail(date) {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/workout/detail?date=' + date })
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-lg;
	padding-bottom: 160rpx;
	min-height: 100vh;
	background: $color-bg;
}

.page-header {
	display: flex;
	justify-content: space-between;
	align-items: baseline;
	margin-bottom: $spacing-lg;

	.page-title { @include page-title; }
	.header-action {
		font-size: $font-subhead;
		color: $color-primary;
		font-weight: 600;
	}
}

// --- Filter ---
.filter-scroll {
	white-space: nowrap;
	margin: 0 -#{$spacing-xl};
	padding: 0 $spacing-xl;
	margin-bottom: $spacing-lg;

	.filter-bar {
		display: inline-flex;
		gap: $spacing-sm;

		.filter-pill {
			display: inline-block;
			padding: $spacing-sm $spacing-lg;
			border-radius: $radius-full;
			background: $color-fill;
			font-size: $font-footnote;
			color: $color-label-tertiary;
			font-weight: 500;
			transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);

			&.active {
				background: var(--accent-fill);
				color: #ffffff;
			}
			&:active { transform: scale(0.94); }
		}
	}
}

// --- Skeleton ---
.skeleton-list {
	.skeleton-card {
		@include card;
		margin-bottom: $spacing-sm;
		padding: $spacing-xl;
	}
	.skeleton-header {
		margin-bottom: $spacing-md;
	}
	.skeleton-line {
		@include skeleton-shimmer;
		height: 28rpx;
		margin-bottom: $spacing-sm;
	}
	.skeleton-title { width: 40%; }
	.skeleton-meta { width: 25%; height: 20rpx; }
	.skeleton-tags {
		display: flex;
		gap: $spacing-xs;
	}
	.skeleton-tag {
		@include skeleton-shimmer;
		width: 100rpx;
		height: 44rpx;
		border-radius: $spacing-xs;
	}
}

// --- Day Card ---
.day-card {
	@include card;
	margin-bottom: $spacing-sm;
	@include press-effect;
	@include stagger-fade(8);

	.day-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: $spacing-md;

		.day-date-wrap {
			.day-label {
				display: block;
				font-size: $font-headline;
				font-weight: 600;
				color: $color-label;
			}
			.day-date {
				display: block;
				font-size: $font-caption2;
				color: $color-label-quaternary;
				margin-top: 4rpx;
			}
		}

		.day-meta {
			display: flex;
			align-items: center;
			gap: $spacing-xs;

			.day-count {
				font-size: $font-footnote;
				color: $color-label-quaternary;
				font-weight: 500;
			}
			.sf-chevron {
				font-size: 36rpx;
				color: $color-separator-opaque;
				font-weight: 300;
			}
		}
	}

	.day-tags {
		display: flex;
		flex-wrap: wrap;
		gap: $spacing-xs;

		.exercise-tag {
			padding: 6rpx $spacing-md;
			background: $color-primary-light;
			color: $color-primary;
			border-radius: $spacing-xs;
			font-size: $font-caption1;
			font-weight: 500;
		}
		.exercise-more {
			padding: 6rpx $spacing-sm;
			color: $color-label-quaternary;
			font-size: $font-caption1;
			font-weight: 500;
		}
	}
}

// --- Empty ---
.empty {
	@include empty-state;

	.empty-icon-letter {
		font-size: 44rpx;
		font-weight: 700;
		color: $color-label-quaternary;
	}
}
</style>
