<template>
	<view class="page">
		<TopSafeHeader title="训练计划" show-back />

		<!-- 每周训练排程 -->
		<view class="schedule-card">
			<view class="rec-header">
				<view>
					<text class="rec-title">每周训练排程</text>
					<text class="rec-sub">点击星期可单独指定模板或设为休息日</text>
				</view>
				<view class="sched-head-actions">
					<view class="sched-preset-pill primary" @tap="openPlanGenerator">
						<text>智能生成</text>
					</view>
					<view class="sched-preset-pill" @tap="openSplitPlanPicker">
						<text>分化预设</text>
					</view>
				</view>
			</view>
			<view class="sched-grid">
				<view
					v-for="wd in scheduleWeekdays"
					:key="wd.key"
					class="sched-cell"
					:class="{
						today: wd.key === todayWeekdayKey,
						assigned: workoutSchedule[wd.key] && workoutSchedule[wd.key].type !== 'rest',
						rest: workoutSchedule[wd.key] && workoutSchedule[wd.key].type === 'rest'
					}"
					@tap="openSchedulePicker(wd)"
				>
					<text class="sched-day">{{ wd.short }}</text>
					<text class="sched-tag">{{ getScheduleShortLabel(wd.key) }}</text>
				</view>
			</view>
			<view v-if="todayScheduleSummary" class="today-sched-bar" @tap="startTodayFromPlan">
				<text class="tsb-text">今日排程：{{ todayScheduleSummary.title }}</text>
				<text class="tsb-go">{{ todayScheduleSummary.type === 'rest' ? '修改' : '立即开练 ›' }}</text>
			</view>
		</view>

		<!-- 训练模板库（我的云端模板 + 16 套全分化内置模板） -->
		<view class="section-head">
			<text class="section-title">训练模板</text>
			<view class="create-tpl-pill" @tap="openCreateTemplate">
				<AppleIcon name="plus" color="#ffffff" :size="20" />
				<text>新建模板</text>
			</view>
		</view>

		<!-- 分化筛选芯片条 -->
		<scroll-view scroll-x class="split-filter-scroll" :show-scrollbar="false">
			<view class="split-filter-bar">
				<text
					v-for="cat in splitCategories"
					:key="cat"
					class="split-pill"
					:class="{ active: selectedSplitCat === cat }"
					@tap="selectedSplitCat = cat"
				>{{ cat }}</text>
			</view>
		</scroll-view>

		<!-- 纵向列表展示（比横向窄卡更易浏览与管理） -->
		<view class="tpl-list">
			<!-- 用户自定义云端模板 -->
			<view
				v-for="tpl in visibleCustomTemplates"
				:key="'custom-' + tpl.id"
				class="tpl-list-card custom"
				@tap="startFromCustomTemplate(tpl)"
			>
				<view class="tpl-card-top">
					<text class="tpl-badge">{{ tpl.use_count > 0 ? '已练 ' + tpl.use_count + ' 次' : '我的模板' }}</text>
					<view class="tpl-card-ops">
						<text class="tpl-edit" @tap.stop="openEditTemplate(tpl)">编辑</text>
						<text class="tpl-del" @tap.stop="confirmDeleteTemplate(tpl)">删除</text>
					</view>
				</view>
				<text class="tpl-name">{{ tpl.name }}</text>
				<text class="tpl-sub">{{ formatTemplatePreview(tpl) }}</text>
				<view class="tpl-footer">
					<text class="tpl-count tabular-nums">{{ (tpl.exercises || []).length }} 个动作</text>
					<text class="tpl-go">立即开练 ›</text>
				</view>
			</view>

			<!-- 内置全分化模板 -->
			<view
				v-for="r in visibleBuiltinTemplates"
				:key="r.id"
				class="tpl-list-card"
				@tap="startFromRoutine(r)"
			>
				<view class="tpl-card-top">
					<text class="tpl-badge builtin">{{ r.split || '经典分化' }}</text>
					<text class="tpl-edit" @tap.stop="openCloneRoutine(r)">复制微调</text>
				</view>
				<text class="tpl-name">{{ r.title }}</text>
				<text class="tpl-sub">{{ r.subtitle }}</text>
				<view class="tpl-footer">
					<text class="tpl-count tabular-nums">{{ r.exerciseNames.length }} 个动作</text>
					<text class="tpl-go">立即开练 ›</text>
				</view>
			</view>

			<!-- 「我的」分类暂无自定义模板时的空状态引导 -->
			<view v-if="selectedSplitCat === '我的' && visibleCustomTemplates.length === 0" class="tpl-empty-card" @tap="openCreateTemplate">
				<view class="add-tpl-icon">
					<AppleIcon name="plus" color="#0062CE" :size="36" />
				</view>
				<text class="add-tpl-title">还没有自定义模板</text>
				<text class="add-tpl-sub">从 118+ 动作库自由搭配你的专属分化，或复制任意内置模板微调</text>
			</view>
		</view>

		<!-- 每周训练排程选择弹窗 -->
		<view v-if="showScheduleModal && activeScheduleDay" class="tpl-modal-mask" @tap="showScheduleModal = false">
			<view class="tpl-modal-box" @tap.stop>
				<text class="tpl-modal-title">安排 {{ activeScheduleDay.label }} 训练计划</text>
				<scroll-view scroll-y class="sched-opt-scroll">
					<view class="sched-opt-item" @tap="assignSchedulePlan({ type: 'rest', id: 'rest', title: '休息日' })">
						<text class="so-name">休息日</text>
						<text class="so-sub">主动恢复与营养补充</text>
					</view>
					<view
						v-for="tpl in customTemplates"
						:key="'sc-c-' + tpl.id"
						class="sched-opt-item"
						@tap="assignSchedulePlan({ type: 'custom', id: tpl.id, title: tpl.name })"
					>
						<text class="so-name">{{ tpl.name }}</text>
						<text class="so-sub">我的云端模板 · {{ (tpl.exercises || []).length }} 个动作</text>
					</view>
					<view
						v-for="r in builtinTemplates"
						:key="'sc-b-' + r.id"
						class="sched-opt-item"
						@tap="assignSchedulePlan({ type: 'builtin', id: r.id, title: r.title })"
					>
						<text class="so-name">{{ r.title }}</text>
						<text class="so-sub">{{ r.subtitle }}</text>
					</view>
					<view v-if="workoutSchedule[activeScheduleDay.key]" class="sched-opt-item clear" @tap="assignSchedulePlan(null)">
						<text class="so-name danger">清除当天排程</text>
					</view>
				</scroll-view>
				<view class="tpl-modal-actions">
					<view class="tpl-modal-btn cancel" @tap="showScheduleModal = false"><text>取消</text></view>
				</view>
			</view>
		</view>

		<!-- 一键套用整周分化排程弹窗 -->
		<view v-if="showSplitPlanModal" class="tpl-modal-mask" @tap="showSplitPlanModal = false">
			<view class="tpl-modal-box" @tap.stop>
				<text class="tpl-modal-title">一键套用整周分化</text>
				<text class="split-modal-sub">套用后仍可点击任意星期单独改为自定义模板或休息日</text>
				<scroll-view scroll-y class="sched-opt-scroll">
					<view
						v-for="sp in splitPlans"
						:key="sp.id"
						class="sched-opt-item"
						@tap="applyWholeWeekSplit(sp)"
					>
						<view class="sp-head">
							<text class="so-name">{{ sp.name }}</text>
							<text class="sp-badge">{{ sp.badge }}</text>
						</view>
						<text class="so-sub">{{ sp.desc }}</text>
					</view>
				</scroll-view>
				<view class="tpl-modal-actions">
					<view class="tpl-modal-btn cancel" @tap="showSplitPlanModal = false"><text>取消</text></view>
				</view>
			</view>
		</view>

		<!-- 智能周度训练计划生成弹窗 -->
		<view v-if="showGeneratorModal" class="tpl-modal-mask" @tap="showGeneratorModal = false">
			<view class="tpl-modal-box" @tap.stop>
				<text class="tpl-modal-title">智能生成本周训练计划</text>
				<text class="gen-label">1. 选择阶段目标</text>
				<view class="gen-chips">
					<view
						v-for="g in planGoals"
						:key="g.key"
						class="gen-chip"
						:class="{ active: genGoal === g.key }"
						@tap="genGoal = g.key"
					>
						<text class="gc-name">{{ g.label }}</text>
					</view>
				</view>

				<text class="gen-label">2. 每周可训练天数</text>
				<view class="gen-chips">
					<view
						v-for="d in planDaysOptions"
						:key="d"
						class="gen-chip"
						:class="{ active: genDays === d }"
						@tap="genDays = d"
					>
						<text class="gc-name tabular-nums">{{ d }} 天/周</text>
					</view>
				</view>

				<view class="gen-preview" v-if="generatedPlanPreview">
					<text class="gp-title">{{ generatedPlanPreview.title }}</text>
					<text class="gp-desc">{{ generatedPlanPreview.rationale }}</text>
				</view>

				<view class="gen-actions">
					<view class="gen-btn cancel" @tap="showGeneratorModal = false"><text>取消</text></view>
					<view class="gen-btn apply" @tap="applyGeneratedPlan"><text>一键应用并同步</text></view>
				</view>
			</view>
		</view>

		<!-- 可视化新建 / 编辑自定义训练模板弹窗 -->
		<TemplateEditorModal
			:visible="showTplEditor"
			:initial-template="editingTemplate"
			@close="showTplEditor = false"
			@saved="loadTemplates"
		/>
	</view>
</template>

<script>
	import { getWorkoutTemplates, deleteWorkoutTemplate } from '../../api/workout'
	import { getProfile, updateProfile } from '../../api/user'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'
	import {
		WORKOUT_ROUTINES,
		WORKOUT_SPLIT_CATEGORIES,
		WORKOUT_SPLIT_PLANS,
		SCHEDULE_WEEKDAYS,
		buildScheduleFromSplitPlan,
		parseWorkoutSchedule
	} from '../../utils/workoutSession'
	import { PLAN_GOALS, PLAN_DAYS_OPTIONS, generateWeeklyWorkoutPlan } from '../../utils/weeklyPlanGenerator'
	import AppleIcon from '../../components/AppleIcon.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'
	import TemplateEditorModal from '../../components/TemplateEditorModal.vue'

	export default {
		components: { AppleIcon, TopSafeHeader, TemplateEditorModal },
		data() {
			return {
				customTemplates: [],
				builtinTemplates: WORKOUT_ROUTINES.filter(r => r.id !== 'free'),
				splitCategories: WORKOUT_SPLIT_CATEGORIES,
				selectedSplitCat: '全部',
				splitPlans: WORKOUT_SPLIT_PLANS,
				showSplitPlanModal: false,
				planGoals: PLAN_GOALS,
				planDaysOptions: PLAN_DAYS_OPTIONS,
				showGeneratorModal: false,
				genGoal: 'bulk',
				genDays: 3,
				showTplEditor: false,
				editingTemplate: null,
				scheduleWeekdays: SCHEDULE_WEEKDAYS,
				workoutSchedule: {},
				showScheduleModal: false,
				activeScheduleDay: null
			}
		},
		onShow() {
			this.loadTemplates()
			this.loadWorkoutSchedule()
		},
		onShareAppMessage() { return getShareAppMessage('workoutPlan') },
		onShareTimeline() { return getShareTimeline('workoutPlan') },
		computed: {
			todayWeekdayKey() {
				const d = new Date().getDay()
				return d === 0 ? '7' : String(d)
			},
			todayScheduleSummary() {
				return this.workoutSchedule[this.todayWeekdayKey] || null
			},
			generatedPlanPreview() {
				return generateWeeklyWorkoutPlan({ goal: this.genGoal, daysPerWeek: this.genDays })
			},
			visibleCustomTemplates() {
				if (this.selectedSplitCat === '全部' || this.selectedSplitCat === '我的') {
					return this.customTemplates
				}
				return []
			},
			visibleBuiltinTemplates() {
				if (this.selectedSplitCat === '我的') return []
				if (this.selectedSplitCat === '全部') return this.builtinTemplates
				return this.builtinTemplates.filter(r => r.split === this.selectedSplitCat)
			}
		},
		methods: {
			goBack() { uni.navigateBack() },
			formatTemplatePreview(tpl) {
				if (tpl.description) return tpl.description
				const names = (tpl.exercises || []).map(e => e.exercise_name).filter(Boolean)
				return names.length > 0 ? names.slice(0, 5).join(' / ') : '自定义训练动作组合'
			},
			getScheduleShortLabel(dayKey) {
				const item = this.workoutSchedule[dayKey]
				if (!item) return '+'
				if (item.type === 'rest') return '休'
				return String(item.title || '练').slice(0, 2)
			},
			openSchedulePicker(wd) {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.activeScheduleDay = wd
				this.showScheduleModal = true
			},
			openSplitPlanPicker() {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.showSplitPlanModal = true
			},
			openPlanGenerator() {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.showGeneratorModal = true
			},
			async applyGeneratedPlan() {
				const plan = this.generatedPlanPreview
				if (!plan) return
				this.workoutSchedule = plan.schedule
				this.showGeneratorModal = false
				try {
					await updateProfile({
						workout_schedule: JSON.stringify(plan.schedule),
						weekly_workout_goal: plan.weeklyGoal
					})
					uni.showToast({ title: '周计划已生成并同步', icon: 'success' })
				} catch (e) {}
			},
			async applyWholeWeekSplit(sp) {
				const sched = buildScheduleFromSplitPlan(sp.id)
				if (!sched) return
				this.workoutSchedule = sched
				this.showSplitPlanModal = false
				try {
					await updateProfile({ workout_schedule: JSON.stringify(sched) })
					uni.showToast({ title: `已套用「${sp.name}」`, icon: 'success' })
				} catch (e) {}
			},
			async assignSchedulePlan(plan) {
				if (!this.activeScheduleDay) return
				const next = { ...this.workoutSchedule }
				if (!plan) delete next[this.activeScheduleDay.key]
				else next[this.activeScheduleDay.key] = plan
				this.workoutSchedule = next
				this.showScheduleModal = false
				try {
					await updateProfile({ workout_schedule: JSON.stringify(next) })
					uni.showToast({ title: `${this.activeScheduleDay.label}排程已更新`, icon: 'success' })
				} catch (e) {}
			},
			async loadWorkoutSchedule() {
				if (!checkLoggedIn()) { this.workoutSchedule = {}; return }
				try {
					const res = await getProfile()
					this.workoutSchedule = parseWorkoutSchedule(res?.data?.workout_schedule)
				} catch (e) {}
			},
			async loadTemplates() {
				if (!checkLoggedIn()) { this.customTemplates = []; return }
				try {
					const res = await getWorkoutTemplates()
					this.customTemplates = res?.data || []
				} catch (e) {}
			},
			startTodayFromPlan() {
				const plan = this.todayScheduleSummary
				if (!plan) return
				if (plan.type === 'rest') {
					const wd = this.scheduleWeekdays.find(d => d.key === this.todayWeekdayKey)
					if (wd) this.openSchedulePicker(wd)
					return
				}
				if (!checkLoggedIn()) { requireLogin(); return }
				if (plan.type === 'custom' && plan.id) {
					uni.navigateTo({ url: '/pages/workout/add?templateId=' + plan.id })
				} else if (plan.id) {
					uni.navigateTo({ url: '/pages/workout/add?routine=' + plan.id })
				} else {
					uni.navigateTo({ url: '/pages/workout/add' })
				}
			},
			startFromRoutine(routine) {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/workout/add?routine=' + routine.id })
			},
			startFromCustomTemplate(tpl) {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/workout/add?templateId=' + tpl.id })
			},
			openCreateTemplate() {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.editingTemplate = null
				this.showTplEditor = true
			},
			openEditTemplate(tpl) {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.editingTemplate = tpl
				this.showTplEditor = true
			},
			openCloneRoutine(routine) {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.editingTemplate = {
					id: 0,
					name: routine.title + '（自定义）',
					description: routine.subtitle || '',
					routineExerciseNames: routine.exerciseNames || []
				}
				this.showTplEditor = true
			},
			confirmDeleteTemplate(tpl) {
				uni.showModal({
					title: '删除模板',
					content: `确认删除自定义模板「${tpl.name}」？`,
					success: async (res) => {
						if (res.confirm) {
							try {
								await deleteWorkoutTemplate(tpl.id)
								uni.showToast({ title: '已删除', icon: 'success' })
								this.loadTemplates()
							} catch (e) {}
						}
					}
				})
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-lg;
	padding-bottom: calc(80rpx + env(safe-area-inset-bottom));
	min-height: 100vh;
	background: $color-bg;
}

.nav-bar {
	@include nav-bar;
	.nav-back { font-size: $font-callout; color: $color-primary; font-weight: 500; }
	.nav-title { font-size: $font-headline; font-weight: 600; color: $color-label; }
	.nav-placeholder { width: 80rpx; }
}

.schedule-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-lg;
}

.rec-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 16rpx;
}

.rec-title {
	display: block;
	font-size: $font-subhead;
	font-weight: 700;
	color: $color-label;
}

.rec-sub {
	display: block;
	font-size: 20rpx;
	color: $color-label-quaternary;
	margin-top: 2rpx;
}

.sched-preset-pill {
	padding: 8rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	flex-shrink: 0;
	@include press-effect;
	text {
		font-size: 22rpx;
		font-weight: 700;
		color: var(--accent-text);
	}
}

.sched-grid {
	display: grid;
	grid-template-columns: repeat(7, 1fr);
	gap: 8rpx;
}

.sched-cell {
	background: $color-fill;
	border-radius: 14rpx;
	padding: 10rpx 4rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	gap: 6rpx;
	border: 2rpx solid transparent;
	@include press-effect;

	&.today { border-color: var(--accent-fill); }
	&.assigned {
		background: var(--accent-tint);
		.sched-tag { color: var(--accent-text); font-weight: 700; }
	}
	&.rest {
		background: var(--green-tint);
		.sched-tag { color: $color-green; font-weight: 700; }
	}
}

.sched-day {
	font-size: 20rpx;
	color: $color-label-tertiary;
	font-weight: 500;
}

.sched-tag {
	font-size: 22rpx;
	color: $color-label-quaternary;
	font-weight: 600;
}

.today-sched-bar {
	margin-top: 16rpx;
	padding-top: 14rpx;
	border-top: 0.5rpx solid $color-separator;
	display: flex;
	justify-content: space-between;
	align-items: center;
	@include press-effect;

	.tsb-text {
		font-size: $font-footnote;
		font-weight: 600;
		color: $color-label;
	}
	.tsb-go {
		font-size: $font-footnote;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.section-head {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-sm;

	.section-title {
		font-size: $font-headline;
		font-weight: 700;
		color: $color-label;
	}
}

.create-tpl-pill {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 8rpx 20rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	@include press-effect;
	text {
		font-size: 22rpx;
		font-weight: 700;
		color: #ffffff;
	}
}

.split-filter-scroll {
	width: 100%;
	white-space: nowrap;
	margin-bottom: $spacing-md;
}

.split-filter-bar {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: 10rpx;
	padding: 2rpx 0;
}

.split-pill {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	white-space: nowrap;
	padding: 10rpx 24rpx;
	border-radius: 999rpx;
	background: $color-bg-elevated;
	color: $color-label-secondary;
	font-size: 24rpx;
	font-weight: 600;
	&.active {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.tpl-list {
	display: flex;
	flex-direction: column;
	gap: $spacing-sm;
}

.tpl-list-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	@include press-effect;

	&.custom {
		border: 1.5rpx solid var(--accent-tint);
	}
}

.tpl-card-top {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 10rpx;
}

.tpl-badge {
	font-size: 20rpx;
	font-weight: 600;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 4rpx 14rpx;
	border-radius: $radius-full;

	&.builtin {
		color: $color-label-tertiary;
		background: $color-fill;
	}
}

.tpl-card-ops {
	display: flex;
	align-items: center;
	gap: 18rpx;
}

.tpl-edit {
	font-size: 23rpx;
	color: var(--accent-text);
	font-weight: 600;
}

.tpl-del {
	font-size: 23rpx;
	color: $color-red;
	font-weight: 500;
}

.tpl-name {
	display: block;
	font-size: $font-body;
	font-weight: 700;
	color: $color-label;
	margin-bottom: 6rpx;
}

.tpl-sub {
	display: block;
	font-size: $font-caption1;
	color: $color-label-tertiary;
	line-height: 1.45;
}

.tpl-footer {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-top: $spacing-sm;
	padding-top: $spacing-xs;
	border-top: 0.5rpx solid $color-separator;
}

.tpl-count {
	font-size: $font-caption1;
	color: $color-label-quaternary;
}

.tpl-go {
	font-size: $font-footnote;
	font-weight: 600;
	color: var(--accent-text);
}

.tpl-empty-card {
	@include card;
	padding: $spacing-2xl $spacing-lg;
	display: flex;
	flex-direction: column;
	align-items: center;
	text-align: center;
	gap: 10rpx;
	border: 1.5rpx dashed $color-separator-opaque;
	box-shadow: none;
	@include press-effect;
}

.add-tpl-icon {
	width: 72rpx;
	height: 72rpx;
	border-radius: 50%;
	background: var(--accent-tint);
	display: flex;
	align-items: center;
	justify-content: center;
}

.add-tpl-title {
	font-size: $font-subhead;
	font-weight: 700;
	color: var(--accent-text);
}

.add-tpl-sub {
	font-size: $font-caption1;
	color: $color-label-tertiary;
	line-height: 1.5;
}

// --- Modals ---
.tpl-modal-mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.48);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 999;
	padding: $spacing-lg;
}

.tpl-modal-box {
	width: 100%;
	max-width: 640rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-xl;
}

.tpl-modal-title {
	display: block;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.split-modal-sub {
	display: block;
	font-size: 22rpx;
	color: $color-label-tertiary;
	margin-top: 6rpx;
}

.sched-opt-scroll {
	max-height: 52vh;
	margin: $spacing-md 0;
}

.sched-opt-item {
	background: $color-fill;
	border-radius: 16rpx;
	padding: 18rpx 20rpx;
	margin-bottom: 10rpx;
	@include press-effect;

	.so-name {
		display: block;
		font-size: $font-subhead;
		font-weight: 600;
		color: $color-label;
		&.danger { color: $color-red; text-align: center; }
	}
	.so-sub {
		display: block;
		font-size: 22rpx;
		color: $color-label-tertiary;
		margin-top: 4rpx;
	}
}

.sp-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 10rpx;
}

.sp-badge {
	padding: 3rpx 12rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 20rpx;
	font-weight: 700;
	flex-shrink: 0;
}

.tpl-modal-actions {
	display: flex;
	gap: $spacing-sm;
	margin-top: $spacing-md;
}

.tpl-modal-btn {
	flex: 1;
	height: 82rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;

	&.cancel { background: $color-fill; color: $color-label-secondary; }
}

.sched-head-actions {
	display: flex;
	align-items: center;
	gap: 10rpx;
	flex-shrink: 0;
}
.sched-preset-pill.primary {
	background: var(--accent-fill);
	text { color: #ffffff; }
}
.gen-label {
	display: block;
	font-size: 24rpx;
	font-weight: 600;
	color: var(--label-2);
	margin: 16rpx 0 10rpx;
}
.gen-chips {
	display: flex;
	gap: 12rpx;
	flex-wrap: wrap;
}
.gen-chip {
	padding: 12rpx 22rpx;
	border-radius: 999rpx;
	background: var(--fill-2);
	color: var(--label);
	font-size: 24rpx;
	font-weight: 600;
	&.active {
		background: var(--accent-fill);
		color: #ffffff;
	}
}
.gen-preview {
	margin-top: 20rpx;
	padding: 18rpx 20rpx;
	border-radius: 20rpx;
	background: var(--accent-tint);
}
.gp-title {
	display: block;
	font-size: 26rpx;
	font-weight: 700;
	color: var(--label);
}
.gp-desc {
	display: block;
	font-size: 22rpx;
	color: var(--label-2);
	margin-top: 6rpx;
	line-height: 1.45;
}
.gen-actions {
	display: flex;
	gap: 14rpx;
	margin-top: 22rpx;
}
.gen-btn {
	flex: 1;
	height: 82rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;
	&.cancel { background: $color-fill; color: $color-label-secondary; }
	&.apply { background: var(--accent-fill); color: #ffffff; }
}
</style>
