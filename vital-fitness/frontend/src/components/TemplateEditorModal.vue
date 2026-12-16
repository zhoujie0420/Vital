<template>
	<view v-if="visible" class="tpl-mask" @tap="emit('close')">
		<view class="tpl-sheet" @tap.stop>
			<view class="sheet-handle"></view>
			<view class="sheet-head">
				<text class="sheet-title">{{ isEditMode ? '编辑训练模板' : '新建自定义训练模板' }}</text>
				<text class="sheet-close" @tap="emit('close')">关闭</text>
			</view>

			<!-- 子视图切换：模板配置 vs 从动作库添加 -->
			<view v-if="!showExercisePicker" class="editor-body">
				<scroll-view scroll-y class="editor-scroll">
					<view class="field-group">
						<text class="field-label">模板名称</text>
						<input
							v-model="form.name"
							class="field-input"
							placeholder="如：我的胸背超级组 / 居家哑铃全身"
						/>
					</view>

					<view class="field-group">
						<text class="field-label">备注说明（选填）</text>
						<input
							v-model="form.description"
							class="field-input"
							placeholder="如：主打上胸与背阔厚度，约 55 分钟"
						/>
					</view>

					<view class="ex-section-head">
						<text class="field-label">动作列表（{{ form.exercises.length }} 个）</text>
						<view class="add-ex-pill" @tap="openPicker">
							<AppleIcon name="plus" color="#ffffff" :size="22" />
							<text>添加动作</text>
						</view>
					</view>

					<view v-if="form.exercises.length === 0" class="empty-ex-box" @tap="openPicker">
						<AppleIcon name="dumbbell" color="#8E8E93" :size="44" />
						<text class="empty-ex-title">还没有添加动作</text>
						<text class="empty-ex-sub">点击从 118+ 动作库自由挑选，自定义你的专属分化</text>
					</view>

					<view v-else class="ex-list">
						<view v-for="(ex, idx) in form.exercises" :key="ex.exercise_id + '-' + idx" class="ex-row">
							<view class="ex-row-top">
								<view class="ex-info">
									<text class="ex-name">{{ idx + 1 }}. {{ ex.exercise_name }}</text>
									<text class="ex-cat">{{ ex.category || '力量' }}</text>
								</view>
								<view class="ex-ops">
									<text class="op-btn" :class="{ disabled: idx === 0 }" @tap="moveExercise(idx, -1)">↑</text>
									<text class="op-btn" :class="{ disabled: idx === form.exercises.length - 1 }" @tap="moveExercise(idx, 1)">↓</text>
									<text class="op-btn danger" @tap="removeExercise(idx)">✕</text>
								</view>
							</view>
							<view class="ex-row-bottom">
								<view class="stepper-group">
									<text class="sg-label">组数</text>
									<text class="sg-btn" @tap="adjustSets(idx, -1)">−</text>
									<text class="sg-val tabular-nums">{{ ex.default_sets }} 组</text>
									<text class="sg-btn" @tap="adjustSets(idx, 1)">+</text>
								</view>
								<view class="rest-chip" @tap="cycleRest(idx)">
									<AppleIcon name="timer" color="#0062CE" :size="20" />
									<text class="tabular-nums">休 {{ ex.rest_time || 90 }}s</text>
								</view>
							</view>
						</view>
					</view>
				</scroll-view>

				<view class="sheet-footer">
					<view class="btn cancel" @tap="emit('close')"><text>取消</text></view>
					<view class="btn confirm" :class="{ disabled: saving }" @tap="submit">
						<text>{{ saving ? '保存中...' : (isEditMode ? '保存修改' : '保存模板') }}</text>
					</view>
				</view>
			</view>

			<!-- 子视图：从 118+ 动作库多选添加动作 -->
			<view v-else class="picker-body">
				<view class="picker-search">
					<AppleIcon name="search" color="#8E8E93" :size="26" />
					<input
						v-model="searchKw"
						class="picker-search-input"
						placeholder="搜索动作、肌群或器械（如 上胸 / 哑铃 / 龙门架）"
					/>
				</view>

				<scroll-view scroll-x class="cat-scroll" :show-scrollbar="false">
					<view class="cat-row">
						<text
							v-for="cat in categories"
							:key="cat"
							class="cat-pill"
							:class="{ active: pickerCat === cat }"
							@tap="pickerCat = cat"
						>{{ cat }}</text>
					</view>
				</scroll-view>

				<scroll-view scroll-y class="picker-list">
					<view v-if="loadingExercises" class="picker-loading">
						<text>加载动作库中...</text>
					</view>
					<view
						v-for="ex in filteredExercises"
						:key="ex.id"
						class="picker-item"
						:class="{ selected: isPicked(ex.id) }"
						@tap="togglePick(ex.id)"
					>
						<view class="pi-main">
							<view class="pi-name-row">
								<text class="pi-name">{{ ex.name }}</text>
								<text v-if="ex.equipment" class="pi-equip">{{ ex.equipment }}</text>
							</view>
							<text class="pi-sub">{{ ex.primary_muscle || ex.category }}</text>
						</view>
						<view class="pi-check" :class="{ checked: isPicked(ex.id) }">
							<text class="tabular-nums">{{ pickedOrder(ex.id) || '+' }}</text>
						</view>
					</view>
				</scroll-view>

				<view class="sheet-footer">
					<view class="btn cancel" @tap="showExercisePicker = false"><text>返回</text></view>
					<view class="btn confirm" :class="{ disabled: pickedIds.length === 0 }" @tap="confirmPicked">
						<text>{{ pickedIds.length > 0 ? `加入模板 (${pickedIds.length})` : '请先勾选动作' }}</text>
					</view>
				</view>
			</view>
		</view>
	</view>
</template>

<script setup>
	import { ref, reactive, computed, watch } from 'vue'
	import { getExercises, createWorkoutTemplate, updateWorkoutTemplate } from '../api/workout'
	import { loadWorkoutPrefs } from '../utils/workoutPrefs'
	import AppleIcon from './AppleIcon.vue'

	const REST_CYCLE = [60, 90, 120, 150, 180]
	const categories = ['全部', '胸部', '背部', '腿部', '肩部', '手臂', '核心', '有氧']

	const props = defineProps({
		visible: { type: Boolean, default: false },
		/** 传入 { id, name, description, exercises } 为编辑；传入 { id: 0, name, description, routineExerciseNames } 为克隆内置分化；传 null 为空白新建 */
		initialTemplate: { type: Object, default: null }
	})

	const emit = defineEmits(['close', 'saved'])

	const form = reactive({
		id: 0,
		name: '',
		description: '',
		exercises: []
	})

	const saving = ref(false)
	const showExercisePicker = ref(false)
	const loadingExercises = ref(false)
	const allExercises = ref([])
	const searchKw = ref('')
	const pickerCat = ref('全部')
	const pickedIds = ref([])

	const isEditMode = computed(() => Number(form.id) > 0)

	const filteredExercises = computed(() => {
		const kw = (searchKw.value || '').trim().toLowerCase()
		return allExercises.value.filter(ex => {
			const catOk = pickerCat.value === '全部' || ex.category === pickerCat.value
			const kwOk = !kw ||
				(ex.name || '').toLowerCase().includes(kw) ||
				(ex.category || '').toLowerCase().includes(kw) ||
				(ex.equipment || '').toLowerCase().includes(kw) ||
				(ex.primary_muscle || '').toLowerCase().includes(kw)
			return catOk && kwOk
		})
	})

	const ensureExercisesLoaded = async () => {
		if (allExercises.value.length > 0) return
		loadingExercises.value = true
		try {
			const res = await getExercises('')
			allExercises.value = res?.data || []
		} catch (e) {} finally {
			loadingExercises.value = false
		}
	}

	const initForm = async () => {
		const tpl = props.initialTemplate
		const defaultRest = loadWorkoutPrefs().defaultRestSeconds || 90
		showExercisePicker.value = false
		pickedIds.value = []
		searchKw.value = ''
		pickerCat.value = '全部'

		if (!tpl) {
			form.id = 0
			form.name = ''
			form.description = ''
			form.exercises = []
			return
		}

		form.id = Number(tpl.id || 0)
		form.name = tpl.name || ''
		form.description = tpl.description || ''

		if (Array.isArray(tpl.exercises) && tpl.exercises.length > 0) {
			form.exercises = tpl.exercises.map(e => ({
				exercise_id: e.exercise_id,
				exercise_name: e.exercise_name || '',
				category: e.category || '',
				default_sets: Math.max(1, Math.min(12, Number(e.default_sets) || 3)),
				rest_time: Number(e.rest_time) || defaultRest
			}))
			return
		}

		if (Array.isArray(tpl.routineExerciseNames) && tpl.routineExerciseNames.length > 0) {
			await ensureExercisesLoaded()
			const byName = new Map(allExercises.value.map(e => [e.name, e]))
			form.exercises = tpl.routineExerciseNames
				.map(name => byName.get(name))
				.filter(Boolean)
				.map(ex => ({
					exercise_id: ex.id,
					exercise_name: ex.name,
					category: ex.category || '',
					default_sets: 3,
					rest_time: defaultRest
				}))
			return
		}

		form.exercises = []
	}

	watch(() => props.visible, (val) => {
		if (val) {
			initForm()
		}
	})

	const openPicker = async () => {
		pickedIds.value = []
		showExercisePicker.value = true
		await ensureExercisesLoaded()
	}

	const isPicked = (id) => pickedIds.value.includes(id)
	const pickedOrder = (id) => {
		const idx = pickedIds.value.indexOf(id)
		return idx >= 0 ? idx + 1 : ''
	}

	const togglePick = (id) => {
		const idx = pickedIds.value.indexOf(id)
		if (idx >= 0) pickedIds.value.splice(idx, 1)
		else pickedIds.value.push(id)
	}

	const confirmPicked = () => {
		if (pickedIds.value.length === 0) return
		const defaultRest = loadWorkoutPrefs().defaultRestSeconds || 90
		const byId = new Map(allExercises.value.map(e => [e.id, e]))
		for (const id of pickedIds.value) {
			const ex = byId.get(id)
			if (ex) {
				form.exercises.push({
					exercise_id: ex.id,
					exercise_name: ex.name,
					category: ex.category || '',
					default_sets: 3,
					rest_time: defaultRest
				})
			}
		}
		pickedIds.value = []
		showExercisePicker.value = false
	}

	const adjustSets = (idx, delta) => {
		const ex = form.exercises[idx]
		if (!ex) return
		ex.default_sets = Math.max(1, Math.min(12, (Number(ex.default_sets) || 3) + delta))
	}

	const cycleRest = (idx) => {
		const ex = form.exercises[idx]
		if (!ex) return
		const cur = REST_CYCLE.indexOf(Number(ex.rest_time) || 90)
		ex.rest_time = REST_CYCLE[(cur + 1) % REST_CYCLE.length]
	}

	const moveExercise = (idx, dir) => {
		const target = idx + dir
		if (target < 0 || target >= form.exercises.length) return
		const list = [...form.exercises]
		const tmp = list[idx]
		list[idx] = list[target]
		list[target] = tmp
		form.exercises = list
	}

	const removeExercise = (idx) => {
		form.exercises.splice(idx, 1)
	}

	const submit = async () => {
		if (saving.value) return
		const name = (form.name || '').trim()
		if (!name) {
			uni.showToast({ title: '请输入模板名称', icon: 'none' })
			return
		}
		if (form.exercises.length === 0) {
			uni.showToast({ title: '请至少添加一个训练动作', icon: 'none' })
			return
		}
		saving.value = true
		try {
			const payload = {
				name,
				description: (form.description || '').trim(),
				exercises: form.exercises
			}
			if (isEditMode.value) {
				await updateWorkoutTemplate(form.id, payload)
				uni.showToast({ title: '模板已更新', icon: 'success' })
			} else {
				await createWorkoutTemplate(payload)
				uni.showToast({ title: '模板已保存至云端', icon: 'success' })
			}
			emit('saved')
			emit('close')
		} catch (e) {} finally {
			saving.value = false
		}
	}
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.tpl-mask {
	position: fixed;
	inset: 0;
	z-index: 1550;
	background: rgba(0, 0, 0, 0.5);
	display: flex;
	align-items: flex-end;
	justify-content: center;
}

.tpl-sheet {
	width: 100%;
	max-height: 88vh;
	background: $color-bg-elevated;
	border-radius: 32rpx 32rpx 0 0;
	padding: 16rpx $spacing-xl calc(28rpx + env(safe-area-inset-bottom));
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

.sheet-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 18rpx;
	.sheet-title { font-size: $font-headline; font-weight: 700; color: $color-label; }
	.sheet-close { font-size: $font-subhead; font-weight: 600; color: var(--accent-text); }
}

.editor-scroll {
	max-height: 62vh;
}

.field-group {
	margin-bottom: 16rpx;
}

.field-label {
	display: block;
	font-size: 24rpx;
	font-weight: 600;
	color: $color-label-secondary;
	margin-bottom: 8rpx;
}

.field-input {
	width: 100%;
	height: 78rpx;
	padding: 0 20rpx;
	border-radius: 16rpx;
	background: $color-fill;
	font-size: 28rpx;
	color: $color-label;
	box-sizing: border-box;
}

.ex-section-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 12rpx;
	.field-label { margin-bottom: 0; }
}

.add-ex-pill {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 10rpx 20rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	@include press-effect;
	text { font-size: 23rpx; font-weight: 700; color: #ffffff; }
}

.empty-ex-box {
	background: var(--fill-1);
	border: 1.5rpx dashed $color-separator-opaque;
	border-radius: 20rpx;
	padding: 40rpx 24rpx;
	text-align: center;
	display: flex;
	flex-direction: column;
	align-items: center;
	gap: 8rpx;
	margin-bottom: 12rpx;
	.empty-ex-title { font-size: 27rpx; font-weight: 700; color: $color-label; margin-top: 6rpx; }
	.empty-ex-sub { font-size: 22rpx; color: $color-label-tertiary; }
}

.ex-list {
	display: flex;
	flex-direction: column;
	gap: 12rpx;
	padding-bottom: 12rpx;
}

.ex-row {
	background: var(--fill-1);
	border-radius: 18rpx;
	padding: 16rpx 18rpx;
}

.ex-row-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: 12rpx;
}

.ex-info {
	display: flex;
	align-items: baseline;
	gap: 10rpx;
	min-width: 0;
	flex: 1;
}

.ex-name {
	font-size: 27rpx;
	font-weight: 700;
	color: $color-label;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.ex-cat {
	font-size: 21rpx;
	color: $color-label-tertiary;
	flex-shrink: 0;
}

.ex-ops {
	display: flex;
	align-items: center;
	gap: 8rpx;
	flex-shrink: 0;
}

.op-btn {
	width: 48rpx;
	height: 48rpx;
	border-radius: 12rpx;
	background: $color-bg-elevated;
	color: $color-label-secondary;
	font-size: 24rpx;
	font-weight: 700;
	text-align: center;
	line-height: 48rpx;
	&.disabled { opacity: 0.35; }
	&.danger { color: $color-red; background: var(--red-tint); }
}

.ex-row-bottom {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
}

.stepper-group {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.sg-label {
	font-size: 22rpx;
	color: $color-label-tertiary;
}

.sg-btn {
	width: 48rpx;
	height: 48rpx;
	border-radius: 12rpx;
	background: $color-bg-elevated;
	color: $color-label;
	font-size: 28rpx;
	font-weight: 700;
	text-align: center;
	line-height: 48rpx;
}

.sg-val {
	min-width: 72rpx;
	text-align: center;
	font-size: 24rpx;
	font-weight: 700;
	color: $color-label;
}

.rest-chip {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 8rpx 16rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	text { font-size: 22rpx; font-weight: 700; color: var(--accent-text); }
}

// --- Exercise Picker Subview ---
.picker-search {
	display: flex;
	align-items: center;
	gap: 12rpx;
	background: $color-fill;
	border-radius: 16rpx;
	padding: 0 18rpx;
	height: 76rpx;
	margin-bottom: 14rpx;
}

.picker-search-input {
	flex: 1;
	font-size: 26rpx;
	color: $color-label;
}

.cat-scroll {
	width: 100%;
	white-space: nowrap;
	margin-bottom: 14rpx;
}

.cat-row {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: 10rpx;
}

.cat-pill {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	white-space: nowrap;
	padding: 10rpx 22rpx;
	border-radius: 999rpx;
	background: $color-fill;
	color: $color-label-secondary;
	font-size: 23rpx;
	font-weight: 600;
	&.active {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.picker-list {
	max-height: 50vh;
}

.picker-loading {
	padding: 40rpx 0;
	text-align: center;
	font-size: 24rpx;
	color: $color-label-tertiary;
}

.picker-item {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	padding: 16rpx 12rpx;
	border-bottom: 0.5rpx solid $color-separator;
	&.selected {
		background: var(--accent-tint);
		border-radius: 14rpx;
	}
}

.pi-main {
	flex: 1;
	min-width: 0;
}

.pi-name-row {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.pi-name {
	font-size: 27rpx;
	font-weight: 600;
	color: $color-label;
}

.pi-equip {
	padding: 2rpx 10rpx;
	border-radius: 999rpx;
	background: $color-fill;
	color: $color-label-secondary;
	font-size: 19rpx;
	font-weight: 600;
}

.pi-sub {
	display: block;
	font-size: 21rpx;
	color: $color-label-tertiary;
	margin-top: 2rpx;
}

.pi-check {
	width: 48rpx;
	height: 48rpx;
	border-radius: 50%;
	background: $color-fill;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	text { font-size: 24rpx; font-weight: 700; color: var(--accent-text); }
	&.checked {
		background: var(--accent-fill);
		text { color: #ffffff; }
	}
}

.sheet-footer {
	display: flex;
	gap: 14rpx;
	padding-top: 16rpx;
}

.btn {
	flex: 1;
	height: 86rpx;
	border-radius: 20rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;
	text { font-size: 28rpx; font-weight: 700; }
	&.cancel {
		background: $color-fill;
		text { color: $color-label-secondary; }
	}
	&.confirm {
		flex: 1.5;
		background: var(--accent-fill);
		text { color: #ffffff; }
	}
	&.disabled { opacity: 0.45; }
}
</style>
