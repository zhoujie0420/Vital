<template>
	<view
		class="page"
		:class="{ 'keypad-open': keypadVisible, 'immersive-mode': isImmersiveActive }"
		@tap="closeKeypad"
	>
		<!-- 顶部吸顶实时训练 HUD 状态舱 -->
		<view class="hud-sticky" :style="{ paddingTop: topPadding + 'px' }" @tap.stop>
			<view class="nav-bar">
				<view class="nav-left-group">
					<text class="nav-back" @tap.stop="confirmBack">‹</text>
					<view class="timer-pill" :class="{ paused: isPaused }" @tap.stop="togglePause">
						<view class="hud-live-dot" :class="{ paused: isPaused }"></view>
						<text class="timer-clock tabular-nums">{{ elapsedClock }}</text>
					</view>
				</view>

				<view class="nav-right-group">
					<view
						v-if="sessionItems.length > 0"
						class="mode-pill"
						:class="{ focus: immersiveMode }"
						@tap.stop="toggleImmersiveMode"
					>
						<text>{{ immersiveMode ? '专注' : '全景' }}</text>
					</view>
					<text class="unit-pill" :class="{ 'rpe-on': showRpe }" @tap.stop="toggleRpe">RPE</text>
					<text class="unit-pill" @tap.stop="toggleUnit">{{ unit }}</text>
					<view class="finish-pill" :class="{ disabled: saving }" @tap.stop="handleFinishTap">
						<text>{{ saving ? '保存中' : '完成' }}</text>
					</view>
				</view>
			</view>

			<!-- 实时训练总进度条 -->
			<view v-if="sessionItems.length > 0" class="hud-progress-track">
				<view class="hud-progress-fill" :style="{ width: sessionProgressPct + '%' }"></view>
			</view>
		</view>

		<!-- 专注沉浸训练舱（单动作聚焦 + 当前组大舞台 + 深色护眼氛围） -->
		<view v-if="isImmersiveActive" class="cockpit-wrap">
			<!-- 极简会话顶栏：名称 + 实时容量/进度 + 日期 -->
			<view class="cockpit-meta-bar">
				<input
					v-model="sessionTitle"
					class="cockpit-title-input"
					placeholder="本次训练名称"
					@input="persistDraft"
				/>
				<view class="cockpit-meta-right">
					<text class="cockpit-kpi tabular-nums">{{ displayTotalVolume }}{{ unit }}</text>
					<text class="cockpit-kpi-sep">·</text>
					<text class="cockpit-kpi tabular-nums">{{ sessionStats.doneSets }}/{{ sessionStats.validSets }}组</text>
					<picker mode="date" :value="workoutDate" :end="todayStr" @change="onDateChange">
						<text class="cockpit-date tabular-nums">{{ workoutDate === todayStr ? '今天' : workoutDate.slice(5) }}</text>
					</picker>
				</view>
			</view>

			<!-- 横滑动作步骤条 -->
			<scroll-view scroll-x class="step-scroll" :show-scrollbar="false">
				<view class="step-row">
					<view
						v-for="(it, idx) in sessionItems"
						:key="'step-' + it.uid"
						class="step-chip"
						:class="{
							active: idx === safeFocusEIdx,
							completed: isItemAllDone(it)
						}"
						@tap.stop="selectFocusExercise(idx)"
					>
						<text class="step-idx tabular-nums">{{ isItemAllDone(it) ? '✓' : (idx + 1) }}</text>
						<text class="step-name">{{ it.exercise.name }}</text>
						<text class="step-cnt tabular-nums">{{ countItemDoneSets(it) }}/{{ it.sets.length }}</text>
					</view>
					<view class="step-chip add-step" @tap.stop="openAddPicker">
						<text class="step-add-text">+ 加动作</text>
					</view>
				</view>
			</scroll-view>

			<!-- 当前聚焦动作主舱 -->
			<view v-if="focusedItem" class="cockpit-card">
				<!-- 动作大标题 + 快捷工具 -->
				<view class="ck-header">
					<view class="ck-title-block" @tap.stop="openHistoryDrawer(focusedItem)">
						<view class="ck-name-row">
							<text
								v-if="focusedItem.supersetGroup"
								class="superset-tag"
								:style="getSupersetBadgeStyle(focusedItem.supersetGroup)"
							>超级组 {{ focusedItem.supersetGroup }}</text>
							<text class="ck-name">{{ focusedItem.exercise.name }}</text>
						</view>
						<view class="ck-sub-row">
							<text class="ck-cat">{{ focusedItem.exercise.category || '力量' }}</text>
							<text class="ck-sub-sep">·</text>
							<text class="ck-vol tabular-nums">已推 {{ getItemDisplayVolume(focusedItem) }}{{ unit }}</text>
							<text v-if="focusedItem.history && focusedItem.history.total_sessions > 0" class="ck-pr tabular-nums">
								· PR {{ formatPrBadge(focusedItem.history) }}
							</text>
							<text class="ck-archive-link">档案 ›</text>
							<text class="ck-tut-link" @tap.stop="openTutorialForExercise(focusedItem.exercise)">教学 ▶</text>
						</view>
					</view>
					<view class="ck-header-right">
						<view class="ck-rest-pill" @tap.stop="cycleExerciseRest(safeFocusEIdx)">
							<AppleIcon name="timer" color="#60A5FA" :size="22" />
							<text class="tabular-nums">{{ focusedItem.restTime }}s</text>
						</view>
						<view class="ck-more-btn" @tap.stop="toggleCardTools(focusedItem.uid)">
							<text>···</text>
						</view>
					</view>
				</view>

				<!-- 上次动作备忘置顶提醒 -->
				<view v-if="focusedItem.history && focusedItem.history.last_note" class="ck-pinned-memo">
					<text class="ck-memo-tag">上次备忘</text>
					<text class="ck-memo-text">{{ focusedItem.history.last_note }}</text>
				</view>

				<!-- 本次动作备忘输入 -->
				<view v-if="focusedItem.showNoteInput || focusedItem.notes" class="ck-note-bar" @tap.stop>
					<input
						v-model="focusedItem.notes"
						class="ck-note-input"
						placeholder="记一句动作要点（如 座椅4档 / 下次+2.5kg）"
						@input="persistDraft"
					/>
				</view>

				<!-- 折叠式动作管理条（默认隐藏，点 ··· 展开） -->
				<view v-if="expandedToolUid === focusedItem.uid" class="ck-toolbar">
					<view class="ck-tool-btn" :class="{ active: focusedItem.showNoteInput || !!focusedItem.notes }" @tap.stop="toggleItemNote(safeFocusEIdx)">
						<text>备忘</text>
					</view>
					<view class="ck-tool-btn" :class="{ superset: !!focusedItem.supersetGroup }" @tap.stop="toggleSuperset(safeFocusEIdx)">
						<text>{{ focusedItem.supersetGroup ? '解绑' + focusedItem.supersetGroup : '超级组' }}</text>
					</view>
					<view class="ck-tool-btn" @tap.stop="openPlateCalcForItem(safeFocusEIdx)">
						<text>配重</text>
					</view>
					<view class="ck-tool-btn" @tap.stop="openReplacePicker(safeFocusEIdx)">
						<text>替换</text>
					</view>
					<view class="ck-tool-btn" @tap.stop="openSaveTemplateModal">
						<text>存模板</text>
					</view>
					<view class="ck-tool-btn danger" @tap.stop="removeExerciseItem(safeFocusEIdx)">
						<text>移除</text>
					</view>
				</view>

				<!-- 渐进超负荷智能建议条（双进度法） -->
				<view
					v-if="focusedOverloadSuggestion"
					class="ck-overload-bar"
					@tap.stop="applyOverloadSuggestion(safeFocusEIdx)"
				>
					<view class="ck-ov-left">
						<text class="ck-ov-tag">渐进超负荷</text>
						<text class="ck-ov-label tabular-nums">{{ focusedOverloadSuggestion.label }}</text>
						<text class="ck-ov-reason">{{ focusedOverloadSuggestion.reason }}</text>
					</view>
					<view class="ck-ov-btn"><text>一键套用</text></view>
				</view>

				<!-- 当前组焦点舞台（巨型读数 + 防出汗微调 + 一键完成） -->
				<view v-if="focusedSet" class="spotlight-stage" :class="{ 'is-done': focusedSet.done }">
					<view class="spot-top">
						<view class="spot-left-tags">
							<view
								class="spot-set-pill"
								:class="getBadge(focusedItem.sets, safeFocusSIdx).cls"
								@tap.stop="toggleSetType(safeFocusEIdx, safeFocusSIdx)"
							>
								<text class="tabular-nums">第 {{ safeFocusSIdx + 1 }} / {{ focusedItem.sets.length }} 组 · {{ getBadge(focusedItem.sets, safeFocusSIdx).label }}</text>
							</view>
							<text v-if="isRowPR(focusedItem, focusedSet)" class="spot-pr-chip">NEW PR</text>
						</view>
						<view
							v-if="getPrevSet(focusedItem, safeFocusSIdx)"
							class="spot-prev-pill"
							@tap.stop="copyPreviousSet(safeFocusEIdx, safeFocusSIdx)"
						>
							<text class="tabular-nums">上次 {{ getPrevSetText(focusedItem, safeFocusSIdx) }} · 复用</text>
						</view>
					</view>

					<!-- 双巨型数值交互台 -->
					<view class="spot-metrics">
						<!-- 重量 / 负重台 -->
						<view class="spot-box" :class="{ focused: isFieldActive(safeFocusEIdx, safeFocusSIdx, 'weight') }">
							<text class="spot-box-label">{{ isTimed(focusedItem.exercise) ? '负重 (' + unit + ')' : '重量 (' + unit + ')' }}</text>
							<view class="spot-val-tap" @tap.stop="openKeypad(safeFocusEIdx, safeFocusSIdx, 'weight')">
								<text class="spot-big-num tabular-nums">
									{{ (focusedSet.weight === '' || focusedSet.weight === null || focusedSet.weight === undefined) ? '0' : focusedSet.weight }}
								</text>
							</view>
							<view class="spot-steppers">
								<view class="spot-step-btn" @tap.stop="adjustWeight(safeFocusEIdx, safeFocusSIdx, unit === 'lbs' ? -5 : -2.5)">
									<text class="tabular-nums">-{{ unit === 'lbs' ? '5' : '2.5' }}</text>
								</view>
								<view class="spot-step-btn" @tap.stop="adjustWeight(safeFocusEIdx, safeFocusSIdx, unit === 'lbs' ? 5 : 2.5)">
									<text class="tabular-nums">+{{ unit === 'lbs' ? '5' : '2.5' }}</text>
								</view>
							</view>
						</view>

						<!-- 次数 / 时长台 -->
						<view class="spot-box" :class="{ focused: isFieldActive(safeFocusEIdx, safeFocusSIdx, 'reps') }">
							<text class="spot-box-label">{{ isTimed(focusedItem.exercise) ? '时长 (秒)' : '次数 (次)' }}</text>
							<view class="spot-val-tap" @tap.stop="openKeypad(safeFocusEIdx, safeFocusSIdx, 'reps')">
								<text class="spot-big-num tabular-nums">
									{{ focusedSet.reps || (isTimed(focusedItem.exercise) ? '60' : '10') }}
								</text>
							</view>
							<view class="spot-steppers">
								<view class="spot-step-btn" @tap.stop="adjustReps(safeFocusEIdx, safeFocusSIdx, isTimed(focusedItem.exercise) ? -10 : -1)">
									<text class="tabular-nums">{{ isTimed(focusedItem.exercise) ? '-10s' : '-1' }}</text>
								</view>
								<view class="spot-step-btn" @tap.stop="adjustReps(safeFocusEIdx, safeFocusSIdx, isTimed(focusedItem.exercise) ? 10 : 1)">
									<text class="tabular-nums">{{ isTimed(focusedItem.exercise) ? '+10s' : '+1' }}</text>
								</view>
							</view>
						</view>
					</view>

					<!-- 可选 RPE 快捷行 -->
					<view v-if="showRpe" class="spot-rpe-row">
						<text class="spot-rpe-label">RPE 强度</text>
						<view class="spot-rpe-chips">
							<text
								v-for="rv in ['6.5', '7', '8', '9', '10']"
								:key="rv"
								class="spot-rpe-chip tabular-nums"
								:class="{ active: String(focusedSet.rpe || '') === rv }"
								@tap.stop="setFocusedRpe(rv)"
							>{{ rv }}</text>
						</view>
					</view>

					<!-- 巨型主操作按钮 -->
					<view
						v-if="!focusedSet.done"
						class="spot-main-cta"
						@tap.stop="completeFocusedSet"
					>
						<AppleIcon name="check" color="#ffffff" :size="34" />
						<text class="tabular-nums">完成第 {{ safeFocusSIdx + 1 }} 组{{ autoStartRest ? ' · 开始休息' : '' }}</text>
					</view>
					<view
						v-else-if="nextPendingSet && !nextPendingSet.allDone"
						class="spot-main-cta next-ex"
						@tap.stop="jumpToNextPending"
					>
						<text>下一目标：{{ nextPendingSet.item.exercise.name }} 第{{ nextPendingSet.setNumber }}组 →</text>
					</view>
					<view
						v-else
						class="spot-main-cta all-done"
						@tap.stop="handleFinishTap"
					>
						<AppleIcon name="check" color="#ffffff" :size="32" />
						<text>全部训练已完成 · 生成战报</text>
					</view>
				</view>

				<!-- 本动作所有组一览（紧凑清晰，点击切换焦点） -->
				<view class="ck-sets-head">
					<text class="ck-sets-title">本动作组进度（点击任意组切换或编辑）</text>
					<view class="ck-sets-quick">
						<text class="ck-q-btn" @tap.stop="openPlateCalcForItem(safeFocusEIdx)">配重</text>
						<text class="ck-q-btn" @tap.stop="addSet(safeFocusEIdx, 'warmup')">+热身</text>
						<text class="ck-q-btn primary" @tap.stop="addSet(safeFocusEIdx, 'normal')">+加组</text>
					</view>
				</view>

				<view class="ck-set-list">
					<view
						v-for="(s, sIdx) in focusedItem.sets"
						:key="'ck-set-' + sIdx"
						class="ck-set-row"
						:class="{
							active: sIdx === safeFocusSIdx,
							done: s.done
						}"
						@tap.stop="focusSetRow(safeFocusEIdx, sIdx)"
					>
						<view class="ck-set-badge" :class="getBadge(focusedItem.sets, sIdx).cls" @tap.stop="toggleSetType(safeFocusEIdx, sIdx)">
							<text class="tabular-nums">{{ getBadge(focusedItem.sets, sIdx).text }}</text>
						</view>
						<text class="ck-set-val tabular-nums">
							{{ (s.weight === '' || s.weight === null || s.weight === undefined) ? '0' : s.weight }}{{ unit }} × {{ s.reps || (isTimed(focusedItem.exercise) ? '60' : '10') }}{{ isTimed(focusedItem.exercise) ? 's' : '' }}
						</text>
						<text v-if="showRpe && s.rpe" class="ck-set-rpe tabular-nums">RPE {{ s.rpe }}</text>
						<text v-if="isRowPR(focusedItem, s)" class="live-pr-tag">PR</text>
						<view class="ck-set-check" :class="{ checked: s.done }" @tap.stop="toggleSetDone(safeFocusEIdx, sIdx)">
							<AppleIcon name="check" :color="s.done ? '#ffffff' : '#64748B'" :size="24" />
						</view>
					</view>
				</view>
			</view>
		</view>

		<!-- 全景列表模式 & 空白建档引导 -->
		<view v-else class="standard-wrap">
			<!-- 训练会话标题 + 日期 + 实时三项指标 -->
			<view class="session-hero">
				<view class="hero-top">
					<input
						v-model="sessionTitle"
						class="session-title-input"
						placeholder="本次训练名称（如 推日 / 胸肩三头）"
						@input="persistDraft"
					/>
					<picker mode="date" :value="workoutDate" :end="todayStr" @change="onDateChange">
						<view class="date-chip">
							<AppleIcon name="calendar" color="#0062CE" :size="24" />
							<text class="date-chip-text tabular-nums">{{ workoutDate === todayStr ? '今天' : workoutDate.slice(5) }}</text>
						</view>
					</picker>
				</view>

				<view class="hero-stats">
					<view class="hero-stat">
						<text class="hs-val tabular-nums">{{ elapsedClock }}</text>
						<text class="hs-label">已练时长</text>
					</view>
					<view class="hero-divider"></view>
					<view class="hero-stat">
						<text class="hs-val tabular-nums">{{ displayTotalVolume }}</text>
						<text class="hs-label">有效容量 ({{ unit }})</text>
					</view>
					<view class="hero-divider"></view>
					<view class="hero-stat">
						<text class="hs-val tabular-nums">{{ sessionStats.doneSets }}/{{ sessionStats.validSets }}</text>
						<text class="hs-label">完成组数</text>
					</view>
				</view>
			</view>

			<!-- 快捷分化模板（空白状态下显示，支持二/三/四/五分化与全身切换） -->
			<view v-if="sessionItems.length === 0" class="card routine-card">
				<view class="card-head-row">
					<text class="card-label-inline">快速开始 · 全分化模板</text>
					<text class="card-sub-hint">点选直接带入动作</text>
				</view>
				<scroll-view scroll-x class="routine-split-scroll" :show-scrollbar="false">
					<view class="routine-split-row">
						<text
							v-for="sp in ['三分化', '二分化', '四分化', '五分化', '全身']"
							:key="sp"
							class="routine-split-pill"
							:class="{ active: routineSplitTab === sp }"
							@tap="routineSplitTab = sp"
						>{{ sp }}</text>
					</view>
				</scroll-view>
				<view class="routine-grid">
					<view
						v-for="r in filteredRoutines"
						:key="r.id"
						class="routine-item"
						@tap="applyRoutine(r)"
					>
						<text class="routine-title">{{ r.title }}</text>
						<text class="routine-sub">{{ r.subtitle }}</text>
					</view>
				</view>
			</view>

			<!-- 训记风多动作实时训练卡片（精简无干扰工具栏） -->
			<view
				v-for="(item, eIdx) in sessionItems"
				:key="item.uid"
				class="card exercise-card"
				:class="{ 'has-superset': !!item.supersetGroup }"
			>
				<view
					v-if="item.supersetGroup"
					class="superset-rail"
					:style="getSupersetRailStyle(item.supersetGroup)"
				></view>
				<!-- 动作卡片头：点击动作名/PR 直达历史档案抽屉 -->
				<view class="ex-header">
					<view class="ex-title-wrap" @tap.stop="openHistoryDrawer(item)">
						<view class="ex-name-row">
							<text
								v-if="item.supersetGroup"
								class="superset-tag"
								:style="getSupersetBadgeStyle(item.supersetGroup)"
							>超级组 {{ item.supersetGroup }}</text>
							<text class="ex-name">{{ item.exercise.name }}</text>
							<text class="ex-cat">{{ item.exercise.category || '力量' }}</text>
							<text class="ex-hist-link">档案 ›</text>
							<text class="ex-tut-link" @tap.stop="openTutorialForExercise(item.exercise)">教学 ▶</text>
						</view>
						<view class="ex-sub-row">
							<text class="ex-vol tabular-nums">有效容量 {{ getItemDisplayVolume(item) }} {{ unit }}</text>
							<text v-if="item.history && item.history.total_sessions > 0" class="ex-pr-inline tabular-nums">
								· PR {{ formatPrBadge(item.history) }}
							</text>
						</view>
					</view>

					<view class="ex-tools">
						<view class="rest-badge" @tap.stop="cycleExerciseRest(eIdx)">
							<AppleIcon name="timer" color="#0062CE" :size="22" />
							<text class="tabular-nums">{{ item.restTime }}s</text>
						</view>
						<view class="more-tool-pill" :class="{ active: expandedToolUid === item.uid }" @tap.stop="toggleCardTools(item.uid)">
							<text>···</text>
						</view>
					</view>
				</view>

				<!-- 渐进超负荷智能建议 -->
				<view
					v-if="getOverloadSuggestion(item)"
					class="ex-overload-bar"
					@tap.stop="applyOverloadSuggestion(eIdx)"
				>
					<view class="ex-ov-left">
						<text class="ex-ov-tag">超负荷建议</text>
						<text class="ex-ov-text tabular-nums">{{ getOverloadSuggestion(item).label }}</text>
					</view>
					<text class="ex-ov-apply">套用</text>
				</view>

				<!-- 上次动作备忘置顶提醒 -->
				<view v-if="item.history && item.history.last_note" class="pinned-memo">
					<text class="pinned-memo-tag">上次备忘</text>
					<text class="pinned-memo-text">{{ item.history.last_note }}</text>
				</view>

				<!-- 本次单动作独立备忘输入（可展开） -->
				<view v-if="item.showNoteInput || item.notes" class="ex-note-bar" @tap.stop>
					<input
						v-model="item.notes"
						class="ex-note-input"
						placeholder="记一句动作备忘（如 座椅4档 / 下次+2.5kg）"
						@input="persistDraft"
					/>
				</view>

				<!-- 折叠式动作管理条：默认收起减少视觉噪声，点 ··· 展开 -->
				<view v-if="expandedToolUid === item.uid" class="ex-toolbar">
					<view class="tool-btn" :class="{ active: item.showNoteInput || !!item.notes }" @tap.stop="toggleItemNote(eIdx)">
						<text>备忘</text>
					</view>
					<view class="tool-btn" :class="{ superset: !!item.supersetGroup }" @tap.stop="toggleSuperset(eIdx)">
						<text>{{ item.supersetGroup ? '解绑' + item.supersetGroup : '超级组' }}</text>
					</view>
					<view class="tool-btn" @tap.stop="openPlateCalcForItem(eIdx)">
						<text>配重</text>
					</view>
					<view class="tool-btn icon-only" :class="{ disabled: eIdx === 0 }" @tap.stop="moveExercise(eIdx, -1)">
						<text>↑</text>
					</view>
					<view class="tool-btn icon-only" :class="{ disabled: eIdx === sessionItems.length - 1 }" @tap.stop="moveExercise(eIdx, 1)">
						<text>↓</text>
					</view>
					<view class="tool-btn" @tap.stop="openReplacePicker(eIdx)">
						<text>替换</text>
					</view>
					<view class="tool-btn push-right" @tap.stop="removeExerciseItem(eIdx)">
						<text class="danger">移除</text>
					</view>
				</view>

				<!-- 训记 5/6 列表格头：组 | 上次 | 重量 | 次数/时长 | [RPE] | ✓ -->
				<view class="set-table-head" :class="{ 'with-rpe': showRpe }">
					<text class="col-set">组</text>
					<text class="col-prev">上次</text>
					<text class="col-weight">{{ isTimed(item.exercise) ? '负重(' + unit + ')' : '重量(' + unit + ')' }}</text>
					<text class="col-reps">{{ isTimed(item.exercise) ? '时长(秒)' : '次数' }}</text>
					<text v-if="showRpe" class="col-rpe">RPE</text>
					<text class="col-done">完成</text>
				</view>

				<!-- 逐组列表 -->
				<view
					v-for="(s, sIdx) in item.sets"
					:key="sIdx"
					class="set-row-wrap"
				>
					<view
						class="set-row"
						:class="{
							done: s.done,
							active: isRowActive(eIdx, sIdx),
							'next-up': isNextPendingRow(eIdx, sIdx),
							warmup: s.set_type === 'warmup',
							'with-rpe': showRpe
						}"
					>
						<!-- 组类型徽章（点击切换 1/W/D/F） -->
						<view class="col-set">
							<view
								class="set-badge"
								:class="getBadge(item.sets, sIdx).cls"
								@tap.stop="toggleSetType(eIdx, sIdx)"
							>
								<text class="tabular-nums">{{ getBadge(item.sets, sIdx).text }}</text>
							</view>
						</view>

						<!-- 上次对照列（点一下直接抄作业） -->
						<view class="col-prev" @tap.stop="copyPreviousSet(eIdx, sIdx)">
							<text class="prev-text tabular-nums" :class="{ clickable: !!getPrevSet(item, sIdx) }">
								{{ getPrevSetText(item, sIdx) }}
							</text>
						</view>

						<!-- 重量格（点击唤起训记专用底部数字键盘） -->
						<view class="col-weight">
							<view
								class="set-cell-btn tabular-nums"
								:class="{ focused: isFieldActive(eIdx, sIdx, 'weight'), empty: s.weight === '' || s.weight === null || s.weight === undefined }"
								@tap.stop="openKeypad(eIdx, sIdx, 'weight')"
							>
								<text>{{ (s.weight === '' || s.weight === null || s.weight === undefined) ? '0' : s.weight }}</text>
							</view>
						</view>

						<!-- 次数/时长格 + 实时 PR 标记 -->
						<view class="col-reps">
							<view class="reps-wrap">
								<view
									class="set-cell-btn tabular-nums"
									:class="{ focused: isFieldActive(eIdx, sIdx, 'reps'), empty: !s.reps }"
									@tap.stop="openKeypad(eIdx, sIdx, 'reps')"
								>
									<text>{{ s.reps || (isTimed(item.exercise) ? '60' : '10') }}</text>
								</view>
								<text v-if="isRowPR(item, s)" class="live-pr-tag">PR</text>
							</view>
						</view>

						<!-- 可选 RPE 格 -->
						<view v-if="showRpe" class="col-rpe">
							<view
								class="set-cell-btn rpe-btn tabular-nums"
								:class="{ focused: isFieldActive(eIdx, sIdx, 'rpe'), hasVal: !!s.rpe }"
								@tap.stop="openKeypad(eIdx, sIdx, 'rpe')"
							>
								<text>{{ s.rpe || '—' }}</text>
							</view>
						</view>

						<!-- 完成打勾（自动触发超级组跳转或本动作专属休息倒计时） -->
						<view class="col-done">
							<view class="done-btn" :class="{ checked: s.done }" @tap.stop="toggleSetDone(eIdx, sIdx)">
								<AppleIcon name="check" :color="s.done ? '#ffffff' : '#8E8E93'" :size="28" />
							</view>
						</view>
					</view>
				</view>

				<!-- 卡片底栏：+ 添加正式组 / + 热身组 -->
				<view class="card-set-footer">
					<view class="add-set-btn" @tap.stop="addSet(eIdx, 'normal')">
						<text>+ 添加一组</text>
					</view>
					<view class="add-warmup-btn" @tap.stop="addSet(eIdx, 'warmup')">
						<text>+ 热身组</text>
					</view>
				</view>
			</view>

			<!-- 添加动作 & 存为模板 双按钮 -->
			<view class="session-footer-actions">
				<view class="add-exercise-btn" @tap="openAddPicker">
					<AppleIcon name="plus" color="#0062CE" :size="30" />
					<text class="add-exercise-text">添加训练动作</text>
				</view>
				<view v-if="sessionItems.length > 0" class="save-tpl-btn" @tap="openSaveTemplateModal">
					<AppleIcon name="bookmark" color="#0062CE" :size="28" />
					<text class="save-tpl-text">存为模板</text>
				</view>
			</view>

			<!-- 组类型图例提示 + 备注 -->
			<view class="legend-strip">
				<text class="legend-chip type-normal">1 正式</text>
				<text class="legend-chip type-warmup">W 热身(不计容量)</text>
				<text class="legend-chip type-dropset">D 递减</text>
				<text class="legend-chip type-failure">F 力竭</text>
			</view>

			<view class="card notes-card">
				<text class="card-label-inline">训练备注</text>
				<input
					v-model="notes"
					class="notes-input"
					placeholder="记录今日状态、泵感、动作要点（可选）"
					@input="persistDraft"
				/>
			</view>
		</view>

		<!-- 悬浮 Liquid Glass 组间休息进度条（点击可展开全屏倒计时环） -->
		<view
			v-if="restLeft > 0 && !restOverlayOpen"
			class="rest-floating"
			:class="{ raised: keypadVisible, dark: isImmersiveActive }"
			@tap.stop="restOverlayOpen = true"
		>
			<view class="rest-floating-inner">
				<view class="rest-left">
					<AppleIcon name="timer" :color="isImmersiveActive ? '#60A5FA' : '#0062CE'" :size="32" />
					<view>
						<text class="rest-title">组间休息 · {{ restExerciseName }}（点此全屏）</text>
						<text class="rest-time tabular-nums">{{ formatClockText(restLeft) }}</text>
					</view>
				</view>
				<view class="rest-controls" @tap.stop>
					<text class="rest-ctrl-btn" @tap="adjustRest(-15)">-15s</text>
					<text class="rest-ctrl-btn" @tap="adjustRest(15)">+15s</text>
					<text class="rest-ctrl-btn skip" @tap="stopRestTimer">跳过</text>
				</view>
			</view>
			<view class="rest-mini-track">
				<view class="rest-mini-fill" :style="{ width: restProgressPct + '%' }"></view>
			</view>
		</view>

		<!-- 全屏沉浸式组间休息倒计时环 -->
		<ImmersiveRestOverlay
			:visible="restOverlayOpen"
			:rest-left="restLeft"
			:total-seconds="restTotalSeconds"
			:exercise-name="restExerciseName"
			:next-preview="restNextPreview"
			:top-offset="topPadding"
			@adjust="adjustRest"
			@skip="stopRestTimer"
			@minimize="restOverlayOpen = false"
		/>

		<!-- 训记风底部专属数字键盘 -->
		<WorkoutKeypad
			:visible="keypadVisible"
			:field="activeField"
			:value="activeCellValue"
			:unit="unit"
			:is-timed="activeItemIsTimed"
			:can-copy-prev="activeCanCopyPrev"
			:can-delete-set="activeCanDeleteSet"
			:replace-on-next-input="replaceOnNextInput"
			@update:value="onKeypadValueChange"
			@input-started="replaceOnNextInput = false"
			@step="onKeypadStep"
			@next-field="onKeypadNextField"
			@done-set="onKeypadDoneSet"
			@copy-prev="onKeypadCopyPrev"
			@duplicate-set="onKeypadDuplicateSet"
			@delete-set="onKeypadDeleteSet"
			@open-plate="openPlateCalcFromKeypad"
			@close="closeKeypad"
		/>

		<!-- 动作选择弹窗（支持多选批量添加、最近练过与替换动作） -->
		<view v-if="showExercisePicker" class="modal-mask" @tap="showExercisePicker = false">
			<view class="picker-sheet" @tap.stop>
				<view class="sheet-handle"></view>
				<view class="sheet-head">
					<text class="sheet-title">{{ replaceTargetIdx >= 0 ? '替换训练动作' : `选择动作（共 ${filteredExercises.length} 个）` }}</text>
					<text class="sheet-close" @tap="showExercisePicker = false">关闭</text>
				</view>

				<view class="picker-search">
					<AppleIcon name="search" color="#8E8E93" :size="28" />
					<input v-model="exSearch" class="picker-search-input" placeholder="搜索动作、肌群或器械（如 上胸 / 哑铃 / 龙门架）" />
				</view>

				<!-- 铁馆高峰期「同肌群换器械」智能替补推荐 -->
				<view v-if="replaceTargetIdx >= 0 && alternativeExercisesList.length > 0 && !exSearch" class="recent-ex-wrap">
					<text class="recent-ex-label">✨ 同肌群换器械推荐（器械被占一键平替）</text>
					<scroll-view scroll-x class="recent-ex-scroll" :show-scrollbar="false">
						<view class="recent-ex-row">
							<text
								v-for="alt in alternativeExercisesList"
								:key="'alt-' + alt.id"
								class="recent-ex-chip"
								@tap="onPickerExerciseTap(alt)"
							>{{ alt.name }} · {{ alt._equipLabel }}</text>
						</view>
					</scroll-view>
				</view>

				<!-- 最近练过快捷芯片 -->
				<view v-if="recentExercisesList.length > 0 && !exSearch" class="recent-ex-wrap">
					<text class="recent-ex-label">最近练过</text>
					<scroll-view scroll-x class="recent-ex-scroll" :show-scrollbar="false">
						<view class="recent-ex-row">
							<text
								v-for="rex in recentExercisesList"
								:key="'recent-' + rex.id"
								class="recent-ex-chip"
								:class="{ selected: isPickerSelected(rex.id) }"
								@tap="onPickerExerciseTap(rex)"
							>{{ rex.name }}</text>
						</view>
					</scroll-view>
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
					<view
						v-for="ex in filteredExercises"
						:key="ex.id"
						class="picker-item"
						:class="{ selected: isPickerSelected(ex.id) }"
						@tap="onPickerExerciseTap(ex)"
					>
						<view class="pi-main">
							<view class="pi-name-row">
								<text class="pi-name">{{ ex.name }}</text>
								<text v-if="ex.is_custom" class="pi-custom-tag">自定义</text>
								<text v-else-if="ex.equipment" class="pi-equip-tag">{{ ex.equipment }}</text>
							</view>
							<text class="pi-cat">{{ ex.primary_muscle || ex.category }}{{ ex.difficulty ? ' · ' + ex.difficulty : '' }}</text>
						</view>
						<view class="pi-right-actions">
							<text class="pi-tut-btn" @tap.stop="openTutorialForExercise(ex)">教学</text>
							<text v-if="ex.is_custom" class="pi-del-btn" @tap.stop="confirmDeleteCustomExercise(ex)">删除</text>
							<view v-if="replaceTargetIdx >= 0">
								<text class="pi-add">选择</text>
							</view>
							<view v-else class="pi-check" :class="{ checked: isPickerSelected(ex.id) }">
								<text class="tabular-nums">{{ getPickerSelectedOrder(ex.id) || '+' }}</text>
							</view>
						</view>
					</view>

					<view class="custom-ex-box">
						<text class="custom-ex-title">没找到想练的动作？快速新建</text>
						<view class="custom-ex-row">
							<input v-model="customExName" class="custom-ex-input" placeholder="输入动作名（如 哈克深蹲）" />
							<view class="custom-ex-btn" @tap="createAndSelectExercise"><text>新建并添加</text></view>
						</view>
					</view>
				</scroll-view>

				<!-- 多选确认底栏 -->
				<view v-if="replaceTargetIdx < 0 && pickerSelectedIds.length > 0" class="picker-confirm-bar">
					<view class="picker-confirm-btn" @tap="confirmMultiSelectExercises">
						<text>确认添加（已选 {{ pickerSelectedIds.length }} 个动作）</text>
					</view>
				</view>
			</view>
		</view>

		<!-- 完成前未勾选组智能确认弹窗 -->
		<view v-if="showFinishConfirm" class="modal-mask" @tap="showFinishConfirm = false">
			<view class="tpl-modal" @tap.stop>
				<text class="tpl-modal-title">有 {{ finishUncheckedCount }} 组尚未打勾</text>
				<text class="tpl-modal-desc">
					{{ finishDoneCount > 0 ? `当前已打勾 ${finishDoneCount} 组，另有 ${finishUncheckedCount} 组已填数据但未打勾。请选择保存方式：` : `当前有 ${finishUncheckedCount} 组已填写数据但尚未打勾，是否全部标为完成并保存？` }}
				</text>
				<view class="finish-opt-stack">
					<view class="finish-opt-btn primary" @tap="submitFinishWithMode('all')">
						<text>全部标为完成并保存（{{ finishDoneCount + finishUncheckedCount }} 组）</text>
					</view>
					<view v-if="finishDoneCount > 0" class="finish-opt-btn secondary" @tap="submitFinishWithMode('done_only')">
						<text>仅保存已打勾的 {{ finishDoneCount }} 组</text>
					</view>
					<view class="finish-opt-btn cancel" @tap="showFinishConfirm = false">
						<text>继续训练</text>
					</view>
				</view>
			</view>
		</view>

		<!-- 存为自定义模板弹窗 -->
		<view v-if="showSaveTplModal" class="modal-mask" @tap="showSaveTplModal = false">
			<view class="tpl-modal" @tap.stop>
				<text class="tpl-modal-title">存为我的训练模板</text>
				<text class="tpl-modal-desc">保存当前 {{ templateDraftExercises.length }} 个动作、组数和休息时长，下次一键开练。</text>
				<input
					v-model="tplNameInput"
					class="tpl-name-input"
					placeholder="模板名称（如 胸肩推日 A）"
				/>
				<view class="tpl-modal-actions">
					<view class="tpl-modal-btn cancel" @tap="showSaveTplModal = false"><text>取消</text></view>
					<view class="tpl-modal-btn confirm" @tap="submitSaveTemplate">
						<text>{{ savingTpl ? '保存中...' : '确认保存' }}</text>
					</view>
				</view>
			</view>
		</view>

		<!-- 训练完成战报弹窗 -->
		<view v-if="showSummaryModal && sessionSummary" class="modal-mask">
			<view class="summary-dialog" @tap.stop>
				<view class="summary-badge-wrap">
					<AppleIcon name="trophy" color="#FF9500" :size="56" />
				</view>
				<text class="summary-title">训练完成！</text>
				<text class="summary-sub">{{ sessionSummary.session_title }} · {{ String(sessionSummary.workout_date).slice(0, 10) }}</text>

				<view class="summary-kpi-grid">
					<view class="kpi-box">
						<text class="kpi-val tabular-nums">{{ formatDuration(sessionSummary.duration_seconds) }}</text>
						<text class="kpi-label">训练时长</text>
					</view>
					<view class="kpi-box">
						<text class="kpi-val tabular-nums">{{ Math.round(sessionSummary.total_volume) }} kg</text>
						<text class="kpi-label">有效容量</text>
					</view>
					<view class="kpi-box">
						<text class="kpi-val tabular-nums">{{ sessionSummary.exercise_count }} 动作</text>
						<text class="kpi-label">{{ sessionSummary.total_sets }} 组</text>
					</view>
				</view>

				<view v-if="sessionSummary.new_prs && sessionSummary.new_prs.length > 0" class="pr-celebrate">
					<text class="pr-celebrate-title">🏆 打破 {{ sessionSummary.new_prs.length }} 项个人纪录 (PR)</text>
					<view v-for="(pr, idx) in sessionSummary.new_prs" :key="idx" class="pr-line">
						<text class="pr-name">{{ pr.exercise_name }}</text>
						<text class="pr-detail tabular-nums">
							{{ pr.weight > 0 ? pr.weight + 'kg × ' + pr.reps + ' (1RM ' + pr.estimated_1rm + 'kg)' : '自重 × ' + pr.reps + '次' }}
						</text>
					</view>
				</view>

				<view class="summary-btn-grid">
					<view class="sum-btn poster" @tap="showPosterModal = true">
						<AppleIcon name="image" color="#ffffff" :size="26" />
						<text>生成战报海报</text>
					</view>
					<view class="sum-btn secondary" @tap="copyReport">
						<AppleIcon name="copy" color="#0062CE" :size="26" />
						<text>复制战报</text>
					</view>
					<view v-if="canUpdateSourceTemplate" class="sum-btn update-tpl" @tap="syncUpdateSourceTemplate">
						<AppleIcon name="bookmark" color="#ffffff" :size="26" />
						<text>{{ updatingSourceTpl ? '同步中...' : '同步更新原模板' }}</text>
					</view>
					<view v-else class="sum-btn secondary" @tap="saveCompletedAsTemplate">
						<AppleIcon name="bookmark" color="#0062CE" :size="26" />
						<text>存为模板</text>
					</view>
					<view class="sum-btn done" @tap="closeSummaryAndBack">
						<text>完成返回</text>
					</view>
				</view>
			</view>
		</view>

		<!-- 战报海报预览与保存弹窗 -->
		<WorkoutPosterModal
			:visible="showPosterModal"
			:summary="sessionSummary"
			@close="showPosterModal = false"
		/>

		<!-- 杠铃片配重与 1RM 速算弹窗 -->
		<PlateCalculatorModal
			:visible="showPlateModal"
			:initial-weight="plateTargetWeight"
			:initial-reps="plateTargetReps"
			:unit="unit"
			@close="showPlateModal = false"
			@apply="onPlateApplied"
		/>

		<!-- 训练中动作历史档案抽屉 -->
		<ExerciseHistoryDrawer
			:visible="showHistoryDrawer"
			:exercise="historyDrawerItem?.exercise || null"
			:history="historyDrawerItem?.history || null"
			:unit="unit"
			@close="showHistoryDrawer = false"
			@open-tutorial="openTutorialForExercise"
		/>

		<!-- 动作标准教学与视频示范弹窗 -->
		<ExerciseTutorialModal
			:visible="showTutorialModal"
			:exercise="tutorialExercise"
			@close="showTutorialModal = false"
		/>
	</view>
</template>

<script>
	import {
		getExercises,
		createExercise,
		deleteExercise,
		getExerciseHistory,
		createWorkoutSession,
		getWorkoutTemplates,
		createWorkoutTemplate,
		updateWorkoutTemplate
	} from '../../api/workout'
	import { loadWorkoutPrefs, saveWorkoutPrefs } from '../../utils/workoutPrefs'
	import { isRetryableSyncError, enqueueOfflineWorkoutSession } from '../../utils/offlineSync'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import {
		WORKOUT_ROUTINES,
		nextSetType,
		getSetBadge,
		kgToDisplay,
		displayToKg,
		formatClock,
		formatDurationLabel,
		computeExerciseVolume,
		computeSessionStats,
		formatPreviousSetText,
		buildWorkoutReportText,
		saveActiveDraft,
		loadActiveDraft,
		clearActiveDraft,
		getDraftElapsedSeconds,
		isTimedExercise,
		isSetBeatingPR,
		getSupersetStyle,
		hasTemplateChanged,
		loadRecentExerciseIds,
		recordRecentExerciseIds,
		findNextPendingSet,
		computeOverloadSuggestion,
		recommendAlternativeExercises
	} from '../../utils/workoutSession'
	import AppleIcon from '../../components/AppleIcon.vue'
	import WorkoutPosterModal from '../../components/WorkoutPosterModal.vue'
	import WorkoutKeypad from '../../components/WorkoutKeypad.vue'
	import PlateCalculatorModal from '../../components/PlateCalculatorModal.vue'
	import ExerciseHistoryDrawer from '../../components/ExerciseHistoryDrawer.vue'
	import ImmersiveRestOverlay from '../../components/ImmersiveRestOverlay.vue'
	import ExerciseTutorialModal from '../../components/ExerciseTutorialModal.vue'

	function getTodayStr() {
		const d = new Date()
		return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
	}

	const REST_OPTIONS = [45, 60, 90, 120, 180]
	const RPE_PREF_KEY = 'vital_workout_show_rpe_v1'

	export default {
		components: { AppleIcon, WorkoutPosterModal, WorkoutKeypad, PlateCalculatorModal, ExerciseHistoryDrawer, ImmersiveRestOverlay, ExerciseTutorialModal },
		data() {
			const today = getTodayStr()
			const prefs = loadWorkoutPrefs()
			let savedRpe = false
			try { savedRpe = uni.getStorageSync(RPE_PREF_KEY) === '1' } catch (e) {}
			return {
				todayStr: today,
				workoutDate: today,
				sessionTitle: '自由训练',
				notes: '',
				unit: prefs.unit,
				defaultRestSeconds: prefs.defaultRestSeconds,
				autoStartRest: prefs.autoStartRest,
				restVibrate: prefs.restVibrate,
				immersiveMode: prefs.immersiveMode,
				restFullscreen: prefs.restFullscreen,
				keepScreenOn: prefs.keepScreenOn,
				focusEIdx: 0,
				focusSIdx: 0,
				expandedToolUid: '',
				showRpe: savedRpe,
				routines: WORKOUT_ROUTINES.filter(r => r.id !== 'free'),
				routineSplitTab: '三分化',
				allExercises: [],
				recentExerciseIds: loadRecentExerciseIds(),
				sessionItems: [],
				// 实时计时器（支持切出后后台自动累加）
				accumulatedSeconds: 0,
				resumedAt: Date.now(),
				elapsedSeconds: 0,
				isPaused: false,
				clockTimer: null,
				// 组间休息倒计时
				restLeft: 0,
				restTotalSeconds: 90,
				restOverlayOpen: false,
				restExerciseName: '',
				restTimer: null,
				// 训记专用底部数字键盘状态
				activeRow: null,
				activeField: 'weight', // 'weight' | 'reps' | 'rpe'
				replaceOnNextInput: false,
				// 杠铃片配重计算器
				showPlateModal: false,
				plateTargetRef: null, // { eIdx, sIdx }
				plateTargetWeight: 60,
				plateTargetReps: 8,
				// 动作历史档案抽屉 & 动作教学弹窗
				showHistoryDrawer: false,
				historyDrawerItem: null,
				showTutorialModal: false,
				tutorialExercise: null,
				// 动作选择器（多选批量添加）
				showExercisePicker: false,
				replaceTargetIdx: -1,
				pickerSelectedIds: [],
				categories: ['全部', '胸部', '背部', '腿部', '肩部', '手臂', '核心', '有氧'],
				pickerCat: '全部',
				exSearch: '',
				customExName: '',
				// 保存模板 & 原模板变更回写
				showSaveTplModal: false,
				tplNameInput: '',
				savingTpl: false,
				templateDraftExercises: [],
				sourceTemplateId: 0,
				sourceTemplateOriginal: null,
				templateChanged: false,
				updatingSourceTpl: false,
				templateSynced: false,
				// 完成前未勾选确认弹窗
				showFinishConfirm: false,
				finishDoneCount: 0,
				finishUncheckedCount: 0,
				// 提交 & 战报弹窗
				saving: false,
				showSummaryModal: false,
				sessionSummary: null,
				showPosterModal: false,
				pendingOpts: {}
			}
		},
		computed: {
			topPadding() {
				const app = getApp()
				return (app.globalData?.customBarHeight || 88) + 8
			},
			elapsedClock() {
				return formatClock(this.elapsedSeconds)
			},
			sessionStats() {
				return computeSessionStats(this.sessionItems, this.unit)
			},
			displayTotalVolume() {
				const kg = this.sessionStats.totalVolume || 0
				if (this.unit === 'lbs') return Math.round(kg * 2.20462)
				return Math.round(kg)
			},
			filteredExercises() {
				const kw = (this.exSearch || '').trim().toLowerCase()
				return this.allExercises.filter(ex => {
					const catOk = this.pickerCat === '全部' || ex.category === this.pickerCat
					const kwOk = !kw ||
						(ex.name || '').toLowerCase().includes(kw) ||
						(ex.category || '').toLowerCase().includes(kw) ||
						(ex.equipment || '').toLowerCase().includes(kw) ||
						(ex.primary_muscle || '').toLowerCase().includes(kw) ||
						(ex.secondary_muscles || '').toLowerCase().includes(kw) ||
						(ex.description || '').toLowerCase().includes(kw)
					return catOk && kwOk
				})
			},
			filteredRoutines() {
				return this.routines.filter(r => r.split === this.routineSplitTab)
			},
			recentExercisesList() {
				if (!this.recentExerciseIds.length || !this.allExercises.length) return []
				const map = new Map(this.allExercises.map(e => [e.id, e]))
				return this.recentExerciseIds.map(id => map.get(id)).filter(Boolean).slice(0, 8)
			},
			alternativeExercisesList() {
				if (this.replaceTargetIdx < 0) return []
				const cur = this.sessionItems[this.replaceTargetIdx]?.exercise
				return recommendAlternativeExercises(cur, this.allExercises, 8)
			},
			keypadVisible() {
				return !!(this.activeRow && this.sessionItems[this.activeRow.eIdx]?.sets?.[this.activeRow.sIdx])
			},
			activeCellValue() {
				if (!this.keypadVisible) return ''
				const s = this.sessionItems[this.activeRow.eIdx].sets[this.activeRow.sIdx]
				if (this.activeField === 'weight') return s.weight ?? ''
				if (this.activeField === 'rpe') return s.rpe ?? ''
				return s.reps ?? ''
			},
			activeItemIsTimed() {
				if (!this.keypadVisible) return false
				return this.isTimed(this.sessionItems[this.activeRow.eIdx].exercise)
			},
			activeCanCopyPrev() {
				if (!this.keypadVisible) return false
				return !!this.getPrevSet(this.sessionItems[this.activeRow.eIdx], this.activeRow.sIdx)
			},
			activeCanDeleteSet() {
				if (!this.keypadVisible) return false
				return (this.sessionItems[this.activeRow.eIdx]?.sets?.length || 0) > 1
			},
			canUpdateSourceTemplate() {
				return this.sourceTemplateId > 0 && this.templateChanged && !this.templateSynced
			},
			isImmersiveActive() {
				return this.immersiveMode && this.sessionItems.length > 0
			},
			sessionProgressPct() {
				const total = Number(this.sessionStats.validSets || 0)
				if (total <= 0) return 0
				return Math.min(100, Math.round((Number(this.sessionStats.doneSets || 0) / total) * 100))
			},
			restProgressPct() {
				const total = Math.max(1, this.restTotalSeconds || 90)
				return Math.max(0, Math.min(100, Math.round((this.restLeft / total) * 100)))
			},
			safeFocusEIdx() {
				if (this.sessionItems.length === 0) return 0
				return Math.max(0, Math.min(this.sessionItems.length - 1, this.focusEIdx))
			},
			focusedItem() {
				return this.sessionItems[this.safeFocusEIdx] || null
			},
			focusedOverloadSuggestion() {
				return this.getOverloadSuggestion(this.focusedItem)
			},
			safeFocusSIdx() {
				const sets = this.focusedItem?.sets || []
				if (sets.length === 0) return 0
				return Math.max(0, Math.min(sets.length - 1, this.focusSIdx))
			},
			focusedSet() {
				return this.focusedItem?.sets?.[this.safeFocusSIdx] || null
			},
			nextPendingSet() {
				return findNextPendingSet(this.sessionItems, this.safeFocusEIdx)
			},
			restNextPreview() {
				const nxt = this.nextPendingSet
				if (!nxt) return null
				if (nxt.allDone) {
					return { allDone: true }
				}
				const w = (nxt.set?.weight === '' || nxt.set?.weight === null || nxt.set?.weight === undefined) ? '0' : nxt.set.weight
				const timed = this.isTimed(nxt.item.exercise)
				const r = nxt.set?.reps || (timed ? '60' : '10')
				return {
					allDone: false,
					exerciseName: nxt.item.exercise.name,
					setNumber: nxt.setNumber,
					totalSets: nxt.totalSets,
					targetText: timed ? `${w}${this.unit} · ${r} 秒` : `${w} ${this.unit} × ${r} 次`
				}
			}
		},
		async onLoad(opts) {
			this.pendingOpts = opts || {}
			if (opts?.date) {
				this.workoutDate = opts.date
			}
			this.applyKeepScreenOn(true)
			await this.loadExercises()
			await this.initFromOptions(opts || {})
			this.syncFocusToNextPending()
			this.startClock()
		},
		onShow() {
			this.applyKeepScreenOn(true)
		},
		onHide() {
			this.applyKeepScreenOn(false)
		},
		onUnload() {
			this.applyKeepScreenOn(false)
			this.stopClock()
			this.stopRestTimer()
			if (!this.showSummaryModal && this.sessionItems.length > 0) {
				this.persistDraft()
			}
		},
		methods: {
			formatClockText(sec) { return formatClock(sec) },
			formatDuration(sec) { return formatDurationLabel(sec) },
			applyKeepScreenOn(enable) {
				if (!this.keepScreenOn && enable) return
				try {
					if (typeof uni.setKeepScreenOn === 'function') {
						uni.setKeepScreenOn({ keepScreenOn: !!enable })
					}
				} catch (e) {}
			},
			toggleImmersiveMode() {
				this.immersiveMode = !this.immersiveMode
				saveWorkoutPrefs({ immersiveMode: this.immersiveMode })
				if (this.immersiveMode) {
					this.syncFocusToNextPending()
				}
				uni.showToast({
					title: this.immersiveMode ? '已切换至沉浸专注舱' : '已切换至全景列表',
					icon: 'none'
				})
			},
			toggleCardTools(uid) {
				this.expandedToolUid = this.expandedToolUid === uid ? '' : uid
			},
			countItemDoneSets(item) {
				return (item?.sets || []).filter(s => s.done).length
			},
			isItemAllDone(item) {
				const sets = item?.sets || []
				return sets.length > 0 && sets.every(s => s.done)
			},
			isNextPendingRow(eIdx, sIdx) {
				const nxt = this.nextPendingSet
				return !!(nxt && !nxt.allDone && nxt.eIdx === eIdx && nxt.sIdx === sIdx)
			},
			syncFocusToNextPending() {
				const nxt = findNextPendingSet(this.sessionItems, this.focusEIdx)
				if (nxt) {
					this.focusEIdx = nxt.eIdx
					this.focusSIdx = nxt.sIdx
				}
			},
			selectFocusExercise(eIdx) {
				this.closeKeypad()
				this.focusEIdx = eIdx
				const item = this.sessionItems[eIdx]
				const firstPending = (item?.sets || []).findIndex(s => !s.done)
				this.focusSIdx = firstPending >= 0 ? firstPending : Math.max(0, (item?.sets?.length || 1) - 1)
			},
			focusSetRow(eIdx, sIdx) {
				this.focusEIdx = eIdx
				this.focusSIdx = sIdx
			},
			jumpToNextPending() {
				const nxt = this.nextPendingSet
				if (!nxt || nxt.allDone) return
				this.focusEIdx = nxt.eIdx
				this.focusSIdx = nxt.sIdx
			},
			setFocusedRpe(val) {
				const s = this.focusedSet
				if (!s) return
				s.rpe = String(s.rpe || '') === val ? '' : val
				this.persistDraft()
			},
			completeFocusedSet() {
				this.toggleSetDone(this.safeFocusEIdx, this.safeFocusSIdx)
			},
			openTutorialForExercise(ex) {
				if (!ex) return
				this.closeKeypad()
				this.showHistoryDrawer = false
				this.tutorialExercise = ex
				this.showTutorialModal = true
			},
			getBadge(sets, idx) { return getSetBadge(sets, idx) },
			getItemDisplayVolume(item) {
				const kg = computeExerciseVolume(item.sets, this.unit)
				return this.unit === 'lbs' ? Math.round(kg * 2.20462) : Math.round(kg)
			},
			formatPrBadge(hist) {
				if (!hist) return ''
				if (hist.max_weight > 0) {
					return `${kgToDisplay(hist.max_weight, this.unit)}${this.unit}`
				}
				return `自重×${hist.max_reps}`
			},
			getPrevSet(item, sIdx) {
				const arr = item?.history?.last_sets || []
				return arr[sIdx] || null
			},
			getPrevSetText(item, sIdx) {
				return formatPreviousSetText(this.getPrevSet(item, sIdx), this.unit)
			},
			async loadExercises() {
				try {
					const res = await getExercises('')
					this.allExercises = res?.data || []
				} catch (e) {}
			},
			async initFromOptions(opts) {
				// 1. 恢复进行中的草稿
				if (opts.resume === '1') {
					const draft = loadActiveDraft()
					if (draft) {
						this.sessionTitle = draft.sessionTitle || '自由训练'
						this.workoutDate = draft.workoutDate || this.todayStr
						this.unit = draft.unit || 'kg'
						this.notes = draft.notes || ''
						this.sourceTemplateId = draft.sourceTemplateId || 0
						this.sessionItems = draft.sessionItems || []
						this.isPaused = !!draft.isPaused
						this.accumulatedSeconds = getDraftElapsedSeconds(draft)
						this.resumedAt = Date.now()
						this.elapsedSeconds = this.accumulatedSeconds
						return
					}
				}

				// 1.5 从历史训练「再练一次」快速复用
				if (opts.repeat === '1') {
					try {
						const raw = uni.getStorageSync('vital_repeat_workout_v1')
						uni.removeStorageSync('vital_repeat_workout_v1')
						const data = typeof raw === 'string' ? JSON.parse(raw) : raw
						if (data && Array.isArray(data.items) && data.items.length > 0) {
							this.sessionTitle = data.sessionTitle || '自由训练'
							for (const it of data.items) {
								const ex = this.allExercises.find(e => e.id === it.exercise?.id) || it.exercise
								if (!ex || !ex.id) continue
								let history = null
								if (checkLoggedIn()) {
									try {
										const res = await getExerciseHistory(ex.id)
										history = res?.data || null
									} catch (e) {}
								}
								const sets = (it.sets || []).map(s => ({
									weight: s.weight > 0 ? String(kgToDisplay(s.weight, this.unit)) : '',
									reps: String(s.reps || 10),
									set_type: s.set_type || 'normal',
									done: false
								}))
								this.sessionItems.push({
									uid: `${ex.id}_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
									exercise: ex,
									restTime: it.restTime || 90,
									history,
									sets: sets.length > 0 ? sets : [{ weight: '', reps: '10', set_type: 'normal', done: false }]
								})
							}
							this.persistDraft()
							return
						}
					} catch (e) {}
				}

				// 2. 从云端自定义模板启动
				if (opts.templateId) {
					try {
						const res = await getWorkoutTemplates()
						const tpl = (res?.data || []).find(t => String(t.id) === String(opts.templateId))
						if (tpl) {
							this.sourceTemplateId = tpl.id
							this.sourceTemplateOriginal = tpl
							this.sessionTitle = tpl.name
							for (const te of tpl.exercises || []) {
								const matched = this.allExercises.find(e => e.id === te.exercise_id) || {
									id: te.exercise_id,
									name: te.exercise_name || '训练动作',
									category: te.category || '力量'
								}
								await this.appendExerciseItem(matched, te.default_sets || 3, te.rest_time || 90)
							}
							this.persistDraft()
							return
						}
					} catch (e) {}
				}

				// 3. 从内置推/拉/腿模板启动
				if (opts.routine) {
					const r = WORKOUT_ROUTINES.find(item => item.id === opts.routine)
					if (r) {
						await this.applyRoutine(r)
					}
				}
			},
			// --- 实时计时与防丢草稿 ---
			startClock() {
				this.stopClock()
				this.clockTimer = setInterval(() => {
					if (!this.isPaused) {
						const delta = Math.max(0, Math.floor((Date.now() - this.resumedAt) / 1000))
						this.elapsedSeconds = this.accumulatedSeconds + delta
					}
				}, 1000)
			},
			stopClock() {
				if (this.clockTimer) {
					clearInterval(this.clockTimer)
					this.clockTimer = null
				}
			},
			togglePause() {
				if (this.isPaused) {
					this.resumedAt = Date.now()
					this.isPaused = false
				} else {
					const delta = Math.max(0, Math.floor((Date.now() - this.resumedAt) / 1000))
					this.accumulatedSeconds += delta
					this.elapsedSeconds = this.accumulatedSeconds
					this.isPaused = true
				}
				this.persistDraft()
			},
			persistDraft() {
				if (this.sessionItems.length === 0) {
					clearActiveDraft()
					return
				}
				saveActiveDraft({
					sessionTitle: this.sessionTitle,
					workoutDate: this.workoutDate,
					unit: this.unit,
					sourceTemplateId: this.sourceTemplateId,
					notes: this.notes,
					sessionItems: this.sessionItems,
					isPaused: this.isPaused,
					accumulatedSeconds: this.accumulatedSeconds,
					resumedAt: this.resumedAt
				})
			},
			confirmBack() {
				if (this.sessionItems.length > 0 && !this.showSummaryModal) {
					this.persistDraft()
					uni.showToast({ title: '已暂存，可随时回来继续', icon: 'none' })
				}
				uni.navigateBack()
			},
			onDateChange(e) {
				this.workoutDate = e.detail.value
				this.persistDraft()
			},
			// --- kg / lbs 单位切换 ---
			toggleUnit() {
				const oldUnit = this.unit
				const newUnit = oldUnit === 'kg' ? 'lbs' : 'kg'
				this.sessionItems.forEach(item => {
					item.sets.forEach(s => {
						if (s.weight !== '' && s.weight !== null && s.weight !== undefined) {
							const kg = displayToKg(s.weight, oldUnit)
							s.weight = kgToDisplay(kg, newUnit)
						}
					})
				})
				this.unit = newUnit
				saveWorkoutPrefs({ unit: newUnit })
				this.persistDraft()
				uni.showToast({ title: `已切换为 ${newUnit}`, icon: 'none' })
			},
			toggleRpe() {
				this.showRpe = !this.showRpe
				try { uni.setStorageSync(RPE_PREF_KEY, this.showRpe ? '1' : '0') } catch (e) {}
				if (!this.showRpe && this.activeField === 'rpe') {
					this.activeField = 'reps'
				}
				uni.showToast({ title: this.showRpe ? '已开启 RPE 强度记录' : '已隐藏 RPE 列', icon: 'none' })
			},
			getSupersetRailStyle(group) {
				const st = getSupersetStyle(group)
				if (!st) return {}
				return { backgroundColor: st.border }
			},
			getSupersetBadgeStyle(group) {
				const st = getSupersetStyle(group)
				if (!st) return {}
				return { background: st.bg, color: st.color }
			},
			toggleItemNote(eIdx) {
				const item = this.sessionItems[eIdx]
				if (!item) return
				item.showNoteInput = !item.showNoteInput
			},
			toggleSuperset(eIdx) {
				const item = this.sessionItems[eIdx]
				if (!item) return
				if (item.supersetGroup) {
					const oldGroup = item.supersetGroup
					item.supersetGroup = ''
					// 若该组仅剩 1 个动作则一并解绑
					const remaining = this.sessionItems.filter(it => it.supersetGroup === oldGroup)
					if (remaining.length === 1) remaining[0].supersetGroup = ''
					this.persistDraft()
					uni.showToast({ title: '已解除超级组', icon: 'none' })
					return
				}
				if (this.sessionItems.length < 2) {
					uni.showToast({ title: '至少需要 2 个动作才能组成超级组', icon: 'none' })
					return
				}
				const partner = this.sessionItems[eIdx + 1] || this.sessionItems[eIdx - 1]
				if (partner && partner.supersetGroup) {
					item.supersetGroup = partner.supersetGroup
				} else {
					const used = new Set(this.sessionItems.map(it => it.supersetGroup).filter(Boolean))
					const nextLabel = ['A', 'B', 'C', 'D'].find(l => !used.has(l)) || 'A'
					item.supersetGroup = nextLabel
					if (partner) partner.supersetGroup = nextLabel
				}
				this.persistDraft()
				uni.showToast({ title: `已编入超级组 ${item.supersetGroup}`, icon: 'none' })
			},
			openHistoryDrawer(item) {
				this.closeKeypad()
				this.historyDrawerItem = item
				this.showHistoryDrawer = true
			},
			openPlateCalcForItem(eIdx) {
				const item = this.sessionItems[eIdx]
				if (!item || !item.sets?.length) return
				const sIdx = this.activeRow?.eIdx === eIdx ? this.activeRow.sIdx : Math.max(0, item.sets.findIndex(s => !s.done))
				const safeIdx = sIdx >= 0 ? sIdx : 0
				const s = item.sets[safeIdx]
				this.plateTargetRef = { eIdx, sIdx: safeIdx }
				this.plateTargetWeight = parseFloat(s.weight) || (this.unit === 'lbs' ? 135 : 60)
				this.plateTargetReps = parseInt(s.reps, 10) || 8
				this.closeKeypad()
				this.showPlateModal = true
			},
			openPlateCalcFromKeypad() {
				if (!this.keypadVisible) return
				this.openPlateCalcForItem(this.activeRow.eIdx)
			},
			onPlateApplied(weightStr) {
				if (!this.plateTargetRef) return
				const s = this.sessionItems[this.plateTargetRef.eIdx]?.sets?.[this.plateTargetRef.sIdx]
				if (s) {
					s.weight = String(weightStr)
					this.persistDraft()
				}
			},
			// --- 模板与动作增删改排 ---
			async applyRoutine(routine) {
				this.sessionTitle = routine.title
				for (const name of routine.exerciseNames || []) {
					const found = this.allExercises.find(e => e.name === name)
					if (found) {
						await this.appendExerciseItem(found, 3, this.defaultRestSeconds)
					}
				}
				this.focusEIdx = 0
				this.focusSIdx = 0
				this.persistDraft()
			},
			async appendExerciseItem(exercise, defaultSets = 3, restTime) {
				const effectiveRest = restTime || this.defaultRestSeconds || 90
				const uid = `ex_${exercise.id}_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`
				const item = {
					uid,
					exercise,
					restTime: effectiveRest,
					supersetGroup: '',
					notes: '',
					showNoteInput: false,
					history: null,
					sets: Array.from({ length: defaultSets }, () => ({
						weight: '',
						reps: this.isTimed(exercise) ? '60' : '10',
						set_type: 'normal',
						rpe: '',
						done: false
					}))
				}
				this.sessionItems.push(item)
				await this.hydrateExerciseHistory(item)
				this.persistDraft()
			},
			async hydrateExerciseHistory(item) {
				if (!checkLoggedIn()) return
				try {
					const res = await getExerciseHistory(item.exercise.id)
					const hist = res?.data
					if (hist) {
						item.history = hist
						if (hist.last_sets && hist.last_sets.length > 0) {
							item.sets = hist.last_sets.map(ls => ({
								weight: kgToDisplay(ls.weight, this.unit),
								reps: String(ls.reps || 10),
								set_type: ls.set_type || 'normal',
								rpe: ls.rpe > 0 ? String(ls.rpe) : '',
								done: false
							}))
						}
					}
				} catch (e) {}
			},
			openAddPicker() {
				this.closeKeypad()
				this.replaceTargetIdx = -1
				this.pickerSelectedIds = []
				this.recentExerciseIds = loadRecentExerciseIds()
				this.showExercisePicker = true
			},
			openReplacePicker(eIdx) {
				this.closeKeypad()
				this.replaceTargetIdx = eIdx
				this.pickerSelectedIds = []
				this.showExercisePicker = true
			},
			isPickerSelected(exId) {
				return this.pickerSelectedIds.includes(exId)
			},
			getPickerSelectedOrder(exId) {
				const idx = this.pickerSelectedIds.indexOf(exId)
				return idx >= 0 ? idx + 1 : ''
			},
			async onPickerExerciseTap(ex) {
				if (this.replaceTargetIdx >= 0) {
					await this.selectExerciseFromPicker(ex)
					return
				}
				const idx = this.pickerSelectedIds.indexOf(ex.id)
				if (idx >= 0) {
					this.pickerSelectedIds.splice(idx, 1)
				} else {
					this.pickerSelectedIds.push(ex.id)
				}
			},
			async confirmMultiSelectExercises() {
				if (this.pickerSelectedIds.length === 0) return
				const ids = [...this.pickerSelectedIds]
				this.pickerSelectedIds = []
				this.showExercisePicker = false
				const map = new Map(this.allExercises.map(e => [e.id, e]))
				for (const id of ids) {
					const ex = map.get(id)
					if (ex) {
						await this.appendExerciseItem(ex, 3, this.defaultRestSeconds)
					}
				}
				recordRecentExerciseIds(ids)
				this.recentExerciseIds = loadRecentExerciseIds()
			},
			async selectExerciseFromPicker(ex) {
				this.showExercisePicker = false
				if (this.replaceTargetIdx >= 0 && this.sessionItems[this.replaceTargetIdx]) {
					const target = this.sessionItems[this.replaceTargetIdx]
					target.exercise = ex
					target.history = null
					await this.hydrateExerciseHistory(target)
					this.replaceTargetIdx = -1
					recordRecentExerciseIds([ex.id])
					this.persistDraft()
					return
				}
				await this.appendExerciseItem(ex, 3, this.defaultRestSeconds)
				recordRecentExerciseIds([ex.id])
			},
			confirmDeleteCustomExercise(ex) {
				if (!ex || !ex.is_custom) return
				uni.showModal({
					title: '删除自定义动作',
					content: `确认删除「${ex.name}」吗？（不影响已保存的历史训练记录）`,
					confirmColor: '#FF3B30',
					success: async (res) => {
						if (!res.confirm) return
						try {
							await deleteExercise(ex.id)
							this.allExercises = this.allExercises.filter(item => item.id !== ex.id)
							this.pickerSelectedIds = this.pickerSelectedIds.filter(id => id !== ex.id)
							uni.showToast({ title: '已删除动作', icon: 'success' })
						} catch (e) {}
					}
				})
			},
			async createAndSelectExercise() {
				const name = (this.customExName || '').trim()
				if (!name) {
					uni.showToast({ title: '请输入动作名称', icon: 'none' })
					return
				}
				const category = this.pickerCat === '全部' ? '胸部' : this.pickerCat
				try {
					const res = await createExercise({ name, category })
					const created = res?.data
					if (created) {
						this.allExercises.unshift(created)
						this.customExName = ''
						await this.selectExerciseFromPicker(created)
					}
				} catch (e) {}
			},
			moveExercise(eIdx, dir) {
				const targetIdx = eIdx + dir
				if (targetIdx < 0 || targetIdx >= this.sessionItems.length) return
				const arr = [...this.sessionItems]
				const tmp = arr[eIdx]
				arr[eIdx] = arr[targetIdx]
				arr[targetIdx] = tmp
				this.sessionItems = arr
				this.activeRow = null
				this.persistDraft()
			},
			removeExerciseItem(eIdx) {
				this.sessionItems.splice(eIdx, 1)
				this.activeRow = null
				this.expandedToolUid = ''
				this.syncFocusToNextPending()
				this.persistDraft()
			},
			cycleExerciseRest(eIdx) {
				const item = this.sessionItems[eIdx]
				if (!item) return
				const idx = REST_OPTIONS.indexOf(item.restTime)
				item.restTime = REST_OPTIONS[(idx + 1) % REST_OPTIONS.length]
				this.persistDraft()
				uni.showToast({ title: `${item.exercise.name} 组间休息 ${item.restTime}s`, icon: 'none' })
			},
			getOverloadSuggestion(item) {
				if (!item || !item.history) return null
				return computeOverloadSuggestion(item.history, this.unit, this.isTimed(item.exercise))
			},
			applyOverloadSuggestion(eIdx) {
				const item = this.sessionItems[eIdx]
				const sug = this.getOverloadSuggestion(item)
				if (!item || !sug) return
				let updated = 0
				item.sets.forEach(s => {
					if (!s.done && s.set_type !== 'warmup') {
						s.weight = sug.targetWeight
						s.reps = sug.targetReps
						updated++
					}
				})
				if (updated === 0 && item.sets.length > 0) {
					const last = item.sets[item.sets.length - 1]
					last.weight = sug.targetWeight
					last.reps = sug.targetReps
					updated = 1
				}
				this.persistDraft()
				try { uni.vibrateShort({ type: 'light' }) } catch (e) {}
				uni.showToast({ title: `已套用 ${sug.targetWeight}${this.unit}×${sug.targetReps}`, icon: 'success' })
			},
			// --- 训记风底部专属键盘 & 单组操作 ---
			openKeypad(eIdx, sIdx, field = 'weight') {
				const sameCell = this.activeRow && this.activeRow.eIdx === eIdx && this.activeRow.sIdx === sIdx && this.activeField === field
				this.activeRow = { eIdx, sIdx }
				this.activeField = field
				this.replaceOnNextInput = !sameCell && field !== 'rpe'
			},
			closeKeypad() {
				this.activeRow = null
				this.replaceOnNextInput = false
			},
			isRowActive(eIdx, sIdx) {
				return this.activeRow && this.activeRow.eIdx === eIdx && this.activeRow.sIdx === sIdx
			},
			isFieldActive(eIdx, sIdx, field) {
				return this.isRowActive(eIdx, sIdx) && this.activeField === field
			},
			onKeypadValueChange(val) {
				if (!this.keypadVisible) return
				const s = this.sessionItems[this.activeRow.eIdx].sets[this.activeRow.sIdx]
				if (this.activeField === 'weight') s.weight = val
				else if (this.activeField === 'rpe') s.rpe = val
				else s.reps = val
				this.persistDraft()
			},
			onKeypadStep(delta) {
				if (!this.keypadVisible) return
				this.replaceOnNextInput = false
				if (this.activeField === 'weight') {
					this.adjustWeight(this.activeRow.eIdx, this.activeRow.sIdx, delta)
				} else if (this.activeField === 'reps') {
					this.adjustReps(this.activeRow.eIdx, this.activeRow.sIdx, delta)
				}
			},
			onKeypadNextField() {
				if (!this.keypadVisible) return
				const { eIdx, sIdx } = this.activeRow
				if (this.activeField === 'weight') {
					this.openKeypad(eIdx, sIdx, 'reps')
					return
				}
				if (this.activeField === 'reps' && this.showRpe) {
					this.openKeypad(eIdx, sIdx, 'rpe')
					return
				}
				const item = this.sessionItems[eIdx]
				if (item && sIdx + 1 < item.sets.length) {
					this.openKeypad(eIdx, sIdx + 1, 'weight')
				} else {
					this.closeKeypad()
				}
			},
			onKeypadDoneSet() {
				if (!this.keypadVisible) return
				const { eIdx, sIdx } = this.activeRow
				const s = this.sessionItems[eIdx]?.sets?.[sIdx]
				if (s && !s.done) {
					this.toggleSetDone(eIdx, sIdx)
				} else {
					this.closeKeypad()
				}
			},
			onKeypadCopyPrev() {
				if (!this.keypadVisible) return
				this.copyPreviousSet(this.activeRow.eIdx, this.activeRow.sIdx)
			},
			onKeypadDuplicateSet() {
				if (!this.keypadVisible) return
				this.duplicateSet(this.activeRow.eIdx, this.activeRow.sIdx)
			},
			onKeypadDeleteSet() {
				if (!this.keypadVisible) return
				this.removeSet(this.activeRow.eIdx, this.activeRow.sIdx)
			},
			toggleSetType(eIdx, sIdx) {
				const s = this.sessionItems[eIdx]?.sets?.[sIdx]
				if (!s) return
				s.set_type = nextSetType(s.set_type)
				const badge = getSetBadge(this.sessionItems[eIdx].sets, sIdx)
				uni.showToast({ title: `切换为${badge.label}`, icon: 'none' })
				this.persistDraft()
			},
			copyPreviousSet(eIdx, sIdx) {
				const item = this.sessionItems[eIdx]
				const prev = this.getPrevSet(item, sIdx)
				if (!prev) return
				const s = item.sets[sIdx]
				s.weight = kgToDisplay(prev.weight, this.unit)
				s.reps = String(prev.reps || 10)
				this.persistDraft()
				uni.showToast({ title: '已填入上次数据', icon: 'none' })
			},
			adjustWeight(eIdx, sIdx, delta) {
				const s = this.sessionItems[eIdx]?.sets?.[sIdx]
				if (!s) return
				const cur = parseFloat(s.weight) || 0
				const next = Math.max(0, Math.round((cur + delta) * 10) / 10)
				s.weight = String(next)
				this.persistDraft()
			},
			adjustReps(eIdx, sIdx, delta) {
				const s = this.sessionItems[eIdx]?.sets?.[sIdx]
				if (!s) return
				const cur = parseInt(s.reps, 10) || 0
				const next = Math.max(1, cur + delta)
				s.reps = String(next)
				this.persistDraft()
			},
			duplicateSet(eIdx, sIdx) {
				const sets = this.sessionItems[eIdx]?.sets
				if (!sets || !sets[sIdx]) return
				const src = sets[sIdx]
				sets.splice(sIdx + 1, 0, {
					weight: src.weight,
					reps: src.reps,
					set_type: src.set_type || 'normal',
					done: false
				})
				this.activeRow = { eIdx, sIdx: sIdx + 1 }
				this.persistDraft()
			},
			addSet(eIdx, setType = 'normal') {
				const item = this.sessionItems[eIdx]
				if (!item) return
				const last = item.sets[item.sets.length - 1]
				if (setType === 'warmup') {
					item.sets.unshift({
						weight: last ? String(Math.round((parseFloat(last.weight) || 0) * 0.5)) : '',
						reps: '12',
						set_type: 'warmup',
						done: false
					})
				} else {
					item.sets.push({
						weight: last ? last.weight : '',
						reps: last ? last.reps : '10',
						set_type: 'normal',
						done: false
					})
				}
				this.persistDraft()
			},
			removeSet(eIdx, sIdx) {
				const sets = this.sessionItems[eIdx]?.sets
				if (!sets || sets.length <= 1) return
				sets.splice(sIdx, 1)
				this.activeRow = null
				this.persistDraft()
			},
			isTimed(ex) {
				return isTimedExercise(ex)
			},
			isRowPR(item, set) {
				return isSetBeatingPR(item?.history, set, this.unit)
			},
			toggleSetDone(eIdx, sIdx) {
				const item = this.sessionItems[eIdx]
				const s = item?.sets?.[sIdx]
				if (!s) return
				const r = parseInt(s.reps, 10)
				if (!s.done && (!r || r <= 0)) {
					uni.showToast({ title: this.isTimed(item.exercise) ? '请先填写时长(秒)' : '请先填写次数', icon: 'none' })
					return
				}
				s.done = !s.done
				this.persistDraft()
				if (s.done) {
					if (this.isRowPR(item, s)) {
						try {
							if (typeof uni.vibrateShort === 'function') uni.vibrateShort({ type: 'heavy' })
						} catch (e) {}
						uni.showToast({ title: '新 PR 达成！', icon: 'success' })
					} else if (this.restVibrate) {
						try {
							if (typeof uni.vibrateShort === 'function') uni.vibrateShort({ type: 'light' })
						} catch (e) {}
					}

					// 超级组智能串联：同一超级组内还有同轮次未完成的动作，则先引导继续，不打断节奏
					if (item.supersetGroup) {
						const groupItems = this.sessionItems
							.map((it, idx) => ({ it, idx }))
							.filter(x => x.it.supersetGroup === item.supersetGroup)
						const pendingPartner = groupItems.find(x =>
							x.idx !== eIdx &&
							x.it.sets[sIdx] &&
							!x.it.sets[sIdx].done
						)
						if (pendingPartner) {
							this.focusEIdx = pendingPartner.idx
							this.focusSIdx = sIdx
							if (!this.isImmersiveActive) {
								this.openKeypad(pendingPartner.idx, sIdx, 'reps')
							}
							uni.showToast({
								title: `超级组 ${item.supersetGroup} → 继续「${pendingPartner.it.exercise.name}」`,
								icon: 'none'
							})
							return
						}
					}

					// 专注模式自动推进焦点到下一待练组（若本动作全完成则提示并准备进入下一动作）
					this.focusEIdx = eIdx
					const nextInSame = (item.sets || []).findIndex(st => !st.done)
					if (nextInSame >= 0) {
						this.focusSIdx = nextInSame
					} else {
						const nxtGlobal = findNextPendingSet(this.sessionItems, eIdx)
						if (nxtGlobal && !nxtGlobal.allDone && nxtGlobal.eIdx !== eIdx) {
							this.focusEIdx = nxtGlobal.eIdx
							this.focusSIdx = nxtGlobal.sIdx
						}
					}

					if (this.autoStartRest) {
						this.startRestTimer(item.restTime || this.defaultRestSeconds || 90, item.exercise.name)
					}
					this.closeKeypad()
				}
			},
			// --- 组间休息倒计时（支持全屏倒计时环、最后 3 秒轻震与结束强震动） ---
			startRestTimer(seconds, exName) {
				this.stopRestTimer()
				const dur = Math.max(5, Number(seconds) || 90)
				this.restLeft = dur
				this.restTotalSeconds = dur
				this.restExerciseName = exName || ''
				this.restOverlayOpen = !!this.restFullscreen
				this.restTimer = setInterval(() => {
					if (this.restLeft > 1) {
						this.restLeft--
						if (this.restLeft <= 3 && this.restVibrate) {
							try {
								if (typeof uni.vibrateShort === 'function') uni.vibrateShort({ type: 'light' })
							} catch (e) {}
						}
					} else {
						this.stopRestTimer()
						if (this.restVibrate) {
							try {
								if (typeof uni.vibrateLong === 'function') {
									uni.vibrateLong({})
								} else if (typeof uni.vibrateShort === 'function') {
									uni.vibrateShort({})
								}
								if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
									navigator.vibrate([220, 100, 220])
								}
							} catch (e) {}
						}
						uni.showToast({ title: '休息结束，开始下一组！', icon: 'none' })
					}
				}, 1000)
			},
			adjustRest(delta) {
				const next = Math.max(5, this.restLeft + delta)
				this.restLeft = next
				if (next > this.restTotalSeconds) {
					this.restTotalSeconds = next
				}
			},
			stopRestTimer() {
				if (this.restTimer) {
					clearInterval(this.restTimer)
					this.restTimer = null
				}
				this.restLeft = 0
				this.restOverlayOpen = false
			},
			// --- 存为自定义模板 ---
			openSaveTemplateModal() {
				if (!checkLoggedIn()) { requireLogin(); return }
				if (this.sessionItems.length === 0) return
				this.templateDraftExercises = this.sessionItems.map(item => ({
					exercise_id: item.exercise.id,
					exercise_name: item.exercise.name,
					category: item.exercise.category || '',
					default_sets: Math.max(1, item.sets.length),
					rest_time: item.restTime || 90
				}))
				this.tplNameInput = this.sessionTitle || '我的训练模板'
				this.showSaveTplModal = true
			},
			saveCompletedAsTemplate() {
				if (!this.sessionSummary?.workouts?.length) return
				this.templateDraftExercises = this.sessionSummary.workouts.map(w => ({
					exercise_id: w.exercise_id,
					exercise_name: w.exercise?.name || '',
					category: w.exercise?.category || '',
					default_sets: Math.max(1, w.sets || 3),
					rest_time: w.rest_time || 90
				}))
				this.tplNameInput = this.sessionSummary.session_title || '我的训练模板'
				this.showSaveTplModal = true
			},
			async submitSaveTemplate() {
				const name = (this.tplNameInput || '').trim()
				if (!name) {
					uni.showToast({ title: '请输入模板名称', icon: 'none' })
					return
				}
				this.savingTpl = true
				try {
					await createWorkoutTemplate({
						name,
						exercises: this.templateDraftExercises
					})
					this.showSaveTplModal = false
					uni.showToast({ title: '模板已保存至云端', icon: 'success' })
				} catch (e) {} finally {
					this.savingTpl = false
				}
			},
			// --- 完成前未勾选组智能检测 & 整场提交 ---
			handleFinishTap() {
				if (this.saving) return
				if (!checkLoggedIn()) { requireLogin(); return }
				this.closeKeypad()
				if (this.sessionItems.length === 0) {
					uni.showToast({ title: '请先添加至少一个动作', icon: 'none' })
					return
				}

				let doneValid = 0
				let uncheckedValid = 0
				for (const item of this.sessionItems) {
					for (const s of item.sets || []) {
						const r = parseInt(s.reps, 10)
						const wDisplay = s.weight === '' || s.weight === null || s.weight === undefined ? 0 : parseFloat(s.weight)
						if (!Number.isNaN(wDisplay) && wDisplay >= 0 && r > 0) {
							if (s.done) doneValid++
							else uncheckedValid++
						}
					}
				}

				if (doneValid + uncheckedValid === 0) {
					uni.showToast({ title: '请至少填写一组有效的重量和次数', icon: 'none' })
					return
				}

				if (uncheckedValid > 0) {
					this.finishDoneCount = doneValid
					this.finishUncheckedCount = uncheckedValid
					this.showFinishConfirm = true
					return
				}

				this.finishSession('done_only')
			},
			submitFinishWithMode(mode) {
				this.showFinishConfirm = false
				this.finishSession(mode)
			},
			async finishSession(mode = 'all') {
				if (this.saving) return
				if (!checkLoggedIn()) { requireLogin(); return }
				if (this.sessionItems.length === 0) {
					uni.showToast({ title: '请先添加至少一个动作', icon: 'none' })
					return
				}

				const payloadItems = []
				for (const item of this.sessionItems) {
					const sourceSets = mode === 'done_only'
						? item.sets.filter(s => s.done)
						: item.sets
					const validSets = []
					for (const s of sourceSets) {
						const r = parseInt(s.reps, 10)
						const wDisplay = s.weight === '' || s.weight === null || s.weight === undefined ? 0 : parseFloat(s.weight)
						const rpeVal = s.rpe ? parseFloat(s.rpe) : 0
						if (!Number.isNaN(wDisplay) && wDisplay >= 0 && r > 0) {
							const entry = {
								weight: displayToKg(wDisplay, this.unit),
								reps: r,
								set_type: s.set_type === 'normal' ? '' : s.set_type
							}
							if (rpeVal >= 5 && rpeVal <= 10) {
								entry.rpe = rpeVal
							}
							validSets.push(entry)
						}
					}
					if (validSets.length > 0) {
						payloadItems.push({
							exercise_id: item.exercise.id,
							rest_time: item.restTime || 90,
							superset_group: item.supersetGroup || '',
							notes: (item.notes || '').trim(),
							set_details: validSets
						})
					}
				}

				if (payloadItems.length === 0) {
					uni.showToast({ title: '请至少填写一组有效的重量和次数', icon: 'none' })
					return
				}

				this.templateChanged = this.sourceTemplateId > 0 && hasTemplateChanged(this.sourceTemplateOriginal, this.sessionItems)
				this.templateSynced = false

				this.saving = true
				const workoutISO = this.workoutDate === this.todayStr
					? new Date().toISOString()
					: new Date(this.workoutDate + 'T12:00:00').toISOString()
				const sessionPayload = {
					session_title: (this.sessionTitle || '').trim() || '自由训练',
					workout_date: workoutISO,
					duration_seconds: Math.max(1, this.elapsedSeconds),
					template_id: this.sourceTemplateId || undefined,
					notes: (this.notes || '').trim(),
					items: payloadItems
				}
				try {
					const res = await createWorkoutSession(sessionPayload, { silent: true })
					recordRecentExerciseIds(payloadItems.map(it => it.exercise_id))
					clearActiveDraft()
					this.stopClock()
					this.stopRestTimer()
					this.sessionSummary = res?.data || null
					this.showSummaryModal = true
				} catch (err) {
					if (isRetryableSyncError(err)) {
						const queued = enqueueOfflineWorkoutSession(sessionPayload, {
							title: sessionPayload.session_title
						})
						recordRecentExerciseIds(payloadItems.map(it => it.exercise_id))
						clearActiveDraft()
						this.stopClock()
						this.stopRestTimer()
						uni.showModal({
							title: '已离线安全暂存',
							content: `当前网络不稳定，本场训练（${queued?.exerciseCount || payloadItems.length} 个动作 · ${queued?.totalSets || 0} 组）已暂存至本地待同步队列。联网后进入首页或训练页将自动上传，不会丢失任何数据。`,
							showCancel: false,
							confirmText: '好的',
							success: () => {
								uni.navigateBack()
							}
						})
					} else if (Number(err?.statusCode) !== 401) {
						uni.showToast({ title: err?.message || '保存失败，请重试', icon: 'none' })
					}
				} finally {
					this.saving = false
				}
			},
			async syncUpdateSourceTemplate() {
				if (!this.sourceTemplateId || this.updatingSourceTpl) return
				const exercises = this.sessionItems.map(item => ({
					exercise_id: item.exercise.id,
					exercise_name: item.exercise.name,
					category: item.exercise.category || '',
					default_sets: Math.max(1, item.sets.length),
					rest_time: item.restTime || 90
				}))
				if (exercises.length === 0) return
				this.updatingSourceTpl = true
				try {
					await updateWorkoutTemplate(this.sourceTemplateId, {
						name: this.sourceTemplateOriginal?.name || this.sessionTitle || '我的训练模板',
						description: this.sourceTemplateOriginal?.description || '',
						exercises
					})
					this.templateSynced = true
					uni.showToast({ title: '已同步更新原模板', icon: 'success' })
				} catch (e) {} finally {
					this.updatingSourceTpl = false
				}
			},
			copyReport() {
				const text = buildWorkoutReportText(this.sessionSummary)
				if (!text) return
				uni.setClipboardData({
					data: text,
					success: () => uni.showToast({ title: '战报已复制', icon: 'success' })
				})
			},
			closeSummaryAndBack() {
				this.showSummaryModal = false
				uni.navigateBack()
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0;
	padding-bottom: 220rpx;
	min-height: 100vh;
	background: $color-bg;
	transition: background 0.28s ease;
	&.keypad-open {
		padding-bottom: 620rpx;
	}
	&.immersive-mode {
		background: #0A0D14;
		color: #F8FAFC;
	}
}

.standard-wrap,
.cockpit-wrap {
	padding: $spacing-sm $spacing-lg 0;
}

// --- Sticky Frosted Live HUD ---
.hud-sticky {
	position: sticky;
	top: 0;
	z-index: 40;
	padding-left: $spacing-lg;
	padding-right: $spacing-lg;
	background: rgba(242, 242, 247, 0.86);
	backdrop-filter: blur(22px);
	-webkit-backdrop-filter: blur(22px);
	border-bottom: 0.5rpx solid $color-separator;
}

@media (prefers-color-scheme: dark) {
	.hud-sticky {
		background: rgba(15, 18, 24, 0.88);
	}
}

.page.immersive-mode .hud-sticky {
	background: rgba(10, 13, 20, 0.9);
	border-bottom-color: rgba(255, 255, 255, 0.08);
	.nav-back { color: #60A5FA; }
	.timer-pill {
		background: rgba(59, 130, 246, 0.16);
		.timer-clock { color: #93C5FD; }
		&.paused {
			background: rgba(255, 159, 10, 0.18);
			.timer-clock { color: #FFB340; }
		}
	}
	.unit-pill {
		background: rgba(255, 255, 255, 0.09);
		color: rgba(255, 255, 255, 0.78);
		&.rpe-on {
			background: rgba(59, 130, 246, 0.25);
			color: #93C5FD;
		}
	}
}

.nav-bar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	height: 84rpx;

	.nav-back {
		font-size: 46rpx;
		line-height: 1;
		color: var(--accent-text);
		font-weight: 500;
		padding-right: 12rpx;
	}
}

.nav-left-group {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.hud-live-dot {
	width: 12rpx;
	height: 12rpx;
	border-radius: 50%;
	background: #30D158;
	box-shadow: 0 0 10rpx rgba(48, 209, 88, 0.75);
	&.paused {
		background: #FF9F0A;
		box-shadow: none;
	}
}

.mode-pill {
	padding: 8rpx 18rpx;
	border-radius: $radius-full;
	background: var(--fill-2);
	@include press-effect;
	text {
		font-size: 22rpx;
		font-weight: 700;
		color: $color-label-secondary;
	}
	&.focus {
		background: linear-gradient(135deg, #2563EB, #3B82F6);
		text { color: #ffffff; }
	}
}

.hud-progress-track {
	height: 5rpx;
	background: rgba(142, 142, 147, 0.18);
	margin: 0 (-$spacing-lg);
	overflow: hidden;
}

.hud-progress-fill {
	height: 100%;
	background: linear-gradient(90deg, #3B82F6, #30D158);
	transition: width 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}

.timer-pill {
	display: inline-flex;
	align-items: center;
	gap: 8rpx;
	background: var(--accent-tint);
	padding: 10rpx 22rpx;
	border-radius: $radius-full;
	@include press-effect;

	.timer-clock {
		font-size: $font-subhead;
		font-weight: 700;
		color: var(--accent-text);
	}
}

.nav-right-group {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.unit-pill {
	font-size: $font-caption1;
	font-weight: 700;
	color: $color-label-secondary;
	background: $color-bg-elevated;
	padding: 10rpx 18rpx;
	border-radius: $radius-full;
	text-transform: uppercase;
	@include press-effect;
}

.finish-pill {
	background: var(--accent-fill);
	padding: 10rpx 26rpx;
	border-radius: $radius-full;
	@include press-effect;
	&.disabled { opacity: 0.6; }
	text {
		font-size: $font-footnote;
		font-weight: 600;
		color: #ffffff;
	}
}

// --- Hero Session Card ---
.session-hero {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-md;
}

.hero-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;
}

.session-title-input {
	flex: 1;
	font-size: $font-title3;
	font-weight: 700;
	color: $color-label;
}

.date-chip {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	background: var(--accent-tint);
	padding: 8rpx 16rpx;
	border-radius: $radius-full;

	.date-chip-text {
		font-size: $font-caption1;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.hero-stats {
	display: flex;
	align-items: center;
	padding-top: $spacing-sm;
	border-top: 0.5rpx solid $color-separator;
}

.hero-stat {
	flex: 1;
	text-align: center;
	.hs-val {
		display: block;
		font-size: $font-headline;
		font-weight: 700;
		color: $color-label;
	}
	.hs-label {
		display: block;
		font-size: $font-caption2;
		color: $color-label-quaternary;
		margin-top: 2rpx;
	}
}

.hero-divider {
	width: 1rpx;
	height: 36rpx;
	background: $color-separator;
}

// --- Routine Quick Start ---
.card {
	@include card;
	padding: $spacing-lg;
	margin-bottom: $spacing-md;
}

.card-head-row {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-sm;
}

.card-label-inline {
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label-tertiary;
}

.card-sub-hint {
	font-size: $font-caption2;
	color: $color-label-quaternary;
}

.routine-grid {
	display: flex;
	flex-direction: column;
	gap: $spacing-xs;
}

.routine-item {
	background: $color-fill;
	border-radius: $radius-md;
	padding: $spacing-md $spacing-lg;
	@include press-effect;

	.routine-title {
		display: block;
		font-size: $font-subhead;
		font-weight: 600;
		color: $color-label;
	}
	.routine-sub {
		display: block;
		font-size: $font-caption2;
		color: $color-label-tertiary;
		margin-top: 4rpx;
	}
}

// --- Exercise Card (训记风核心) ---
.exercise-card {
	position: relative;
	padding: $spacing-md $spacing-md $spacing-md;
	&.has-superset {
		padding-left: 30rpx;
	}
}

.superset-rail {
	position: absolute;
	left: 10rpx;
	top: 26rpx;
	bottom: 26rpx;
	width: 6rpx;
	border-radius: 999rpx;
}

.ex-header {
	display: flex;
	justify-content: space-between;
	align-items: flex-start;
	gap: $spacing-sm;
	margin-bottom: 10rpx;
}

.ex-title-wrap {
	flex: 1;
	min-width: 0;
}

.ex-name-row {
	display: flex;
	align-items: center;
	gap: 10rpx;
	flex-wrap: wrap;
}

.ex-name {
	font-size: $font-headline;
	font-weight: 700;
	color: var(--accent-text);
}

.ex-cat {
	font-size: 20rpx;
	color: $color-label-tertiary;
	background: $color-fill;
	padding: 3rpx 12rpx;
	border-radius: $radius-full;
}

.ex-sub-row {
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: 6rpx;
	margin-top: 6rpx;
}

.ex-vol {
	font-size: $font-caption2;
	color: $color-label-tertiary;
	font-weight: 500;
}

.ex-pr-inline {
	font-size: $font-caption2;
	color: $color-orange;
	font-weight: 600;
}

.rest-badge {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	background: var(--accent-tint);
	padding: 8rpx 16rpx;
	border-radius: $radius-full;
	@include press-effect;

	text {
		font-size: $font-caption1;
		font-weight: 700;
		color: var(--accent-text);
	}
}

.ex-toolbar {
	display: flex;
	align-items: center;
	gap: 10rpx;
	padding-bottom: $spacing-sm;
	margin-bottom: $spacing-sm;
	border-bottom: 0.5rpx solid $color-separator;
}

.tool-btn {
	display: inline-flex;
	align-items: center;
	gap: 4rpx;
	padding: 6rpx 14rpx;
	border-radius: $radius-sm;
	background: $color-fill;
	@include press-effect;
	&.disabled { opacity: 0.35; }

	text {
		font-size: 22rpx;
		color: $color-label-secondary;
		font-weight: 500;
		&.accent { color: var(--accent-text); }
		&.danger { color: $color-red; }
	}
}

// --- 5-Column 训记表格 ---
.set-table-head {
	display: flex;
	align-items: center;
	padding: 6rpx 4rpx 10rpx;
	text {
		font-size: 22rpx;
		font-weight: 600;
		color: $color-label-quaternary;
		text-align: center;
	}
}

.col-set { width: 68rpx; display: flex; justify-content: center; flex-shrink: 0; }
.col-prev { width: 132rpx; text-align: center; flex-shrink: 0; }
.col-weight { flex: 1; padding: 0 6rpx; }
.col-reps { width: 120rpx; padding: 0 6rpx; flex-shrink: 0; }
.col-done { width: 80rpx; display: flex; justify-content: center; flex-shrink: 0; }

.set-row-wrap {
	margin-bottom: 10rpx;
}

.set-row {
	display: flex;
	align-items: center;
	padding: 10rpx 4rpx;
	border-radius: $radius-md;
	transition: background 0.18s ease;

	&.done {
		background: rgba(52, 199, 89, 0.12);
	}
	&.active:not(.done) {
		background: var(--accent-tint);
	}
	&.warmup:not(.done) {
		background: rgba(255, 149, 0, 0.06);
	}
}

.set-badge {
	width: 52rpx;
	height: 52rpx;
	border-radius: $radius-sm;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-footnote;
	font-weight: 700;
	@include press-effect;

	&.type-normal { background: $color-fill; color: $color-label; }
	&.type-warmup { background: rgba(255, 149, 0, 0.18); color: $color-orange; }
	&.type-dropset { background: rgba(175, 82, 222, 0.18); color: #AF52DE; }
	&.type-failure { background: rgba(255, 59, 48, 0.16); color: $color-red; }
}

.prev-text {
	font-size: 22rpx;
	color: $color-label-quaternary;
	display: block;
	text-align: center;
	padding: 8rpx 4rpx;

	&.clickable {
		color: $color-label-tertiary;
		text-decoration: underline;
		text-decoration-style: dotted;
	}
}

.reps-wrap {
	position: relative;
	width: 100%;
}

.live-pr-tag {
	position: absolute;
	top: -12rpx;
	right: -8rpx;
	padding: 2rpx 8rpx;
	border-radius: 8rpx;
	background: linear-gradient(135deg, #FF9500, #FF3B30);
	color: #ffffff;
	font-size: 16rpx;
	font-weight: 800;
	line-height: 1.2;
	pointer-events: none;
}

.set-input {
	width: 100%;
	height: 68rpx;
	background: $color-fill;
	border-radius: $radius-sm;
	text-align: center;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
	box-sizing: border-box;
}

.done-btn {
	width: 64rpx;
	height: 64rpx;
	border-radius: $radius-md;
	background: $color-fill;
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;

	&.checked {
		background: $color-green;
	}
}

// --- Gym Quick Stepper Bar ---
.stepper-bar {
	margin-top: 8rpx;
	padding: 12rpx 14rpx;
	background: $color-fill;
	border-radius: $radius-md;
	display: flex;
	flex-direction: column;
	gap: 10rpx;
}

.stepper-group {
	display: flex;
	align-items: center;
	gap: 8rpx;
	flex-wrap: wrap;
}

.stepper-tag {
	font-size: 20rpx;
	color: $color-label-quaternary;
	font-weight: 600;
	width: 48rpx;
}

.step-btn {
	padding: 8rpx 16rpx;
	border-radius: $radius-sm;
	background: $color-bg-elevated;
	font-size: 22rpx;
	font-weight: 600;
	color: $color-label;
	font-variant-numeric: tabular-nums;
	@include press-effect;

	&.accent {
		color: var(--accent-text);
		background: var(--accent-tint);
	}
	&.danger {
		color: $color-red;
	}
	&.muted {
		color: $color-label-quaternary;
		margin-left: auto;
	}
}

// --- Card Set Footer ---
.card-set-footer {
	display: flex;
	gap: $spacing-xs;
	margin-top: $spacing-sm;
}

.add-set-btn, .add-warmup-btn {
	height: 72rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-footnote;
	font-weight: 600;
	@include press-effect;
}

.add-set-btn {
	flex: 2;
	background: $color-fill;
	color: var(--accent-text);
}

.add-warmup-btn {
	flex: 1;
	background: rgba(255, 149, 0, 0.1);
	color: $color-orange;
}

// --- Session Footer Buttons ---
.session-footer-actions {
	display: flex;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;
}

.add-exercise-btn {
	flex: 2;
	height: 88rpx;
	border-radius: $radius-lg;
	background: var(--accent-tint);
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 10rpx;
	@include press-effect;

	.add-exercise-text {
		font-size: $font-subhead;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.save-tpl-btn {
	flex: 1;
	height: 88rpx;
	border-radius: $radius-lg;
	background: $color-bg-elevated;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 8rpx;
	@include press-effect;

	.save-tpl-text {
		font-size: $font-footnote;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.legend-strip {
	display: flex;
	flex-wrap: wrap;
	gap: 10rpx;
	margin-bottom: $spacing-md;
	padding: 0 4rpx;
}

.legend-chip {
	font-size: 20rpx;
	font-weight: 600;
	padding: 4rpx 12rpx;
	border-radius: $radius-full;

	&.type-normal { background: $color-fill; color: $color-label-secondary; }
	&.type-warmup { background: rgba(255, 149, 0, 0.14); color: $color-orange; }
	&.type-dropset { background: rgba(175, 82, 222, 0.14); color: #AF52DE; }
	&.type-failure { background: rgba(255, 59, 48, 0.14); color: $color-red; }
}

.notes-card {
	.notes-input {
		margin-top: $spacing-xs;
		width: 100%;
		height: 76rpx;
		background: $color-fill;
		border-radius: $radius-md;
		padding: 0 $spacing-md;
		font-size: $font-subhead;
		color: $color-label;
		box-sizing: border-box;
	}
}

// --- Floating Rest Timer (Liquid Glass) ---
.rest-floating {
	position: fixed;
	left: $spacing-lg;
	right: $spacing-lg;
	bottom: calc(32rpx + env(safe-area-inset-bottom));
	z-index: 90;
	background: var(--glass-bg, rgba(255, 255, 255, 0.88));
	backdrop-filter: blur(20px);
	-webkit-backdrop-filter: blur(20px);
	border: 1rpx solid var(--glass-border, rgba(0, 0, 0, 0.08));
	border-radius: $radius-xl;
	padding: $spacing-md $spacing-lg;
	display: flex;
	align-items: center;
	justify-content: space-between;
	box-shadow: 0 12rpx 32rpx rgba(0, 0, 0, 0.14);
}

.rest-left {
	display: flex;
	align-items: center;
	gap: $spacing-sm;
	.rest-title { display: block; font-size: 22rpx; color: $color-label-tertiary; }
	.rest-time { display: block; font-size: $font-title3; font-weight: 700; color: var(--accent-text); }
}

.rest-controls {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.rest-ctrl-btn {
	font-size: 22rpx;
	font-weight: 600;
	color: $color-label;
	background: $color-fill;
	padding: 10rpx 16rpx;
	border-radius: $radius-full;
	&.skip { background: var(--accent-fill); color: #ffffff; }
}

// --- Modals & Picker Sheet ---
.modal-mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.48);
	display: flex;
	align-items: flex-end;
	justify-content: center;
	z-index: 999;
}

.picker-sheet {
	width: 100%;
	max-height: 82vh;
	background: $color-bg-elevated;
	border-radius: $radius-xl $radius-xl 0 0;
	padding: $spacing-md $spacing-lg calc(32rpx + env(safe-area-inset-bottom));
	display: flex;
	flex-direction: column;
}

.sheet-handle {
	width: 72rpx;
	height: 8rpx;
	border-radius: 4rpx;
	background: $color-fill-tertiary;
	margin: 0 auto $spacing-md;
}

.sheet-head {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;
	.sheet-title { font-size: $font-headline; font-weight: 700; color: $color-label; }
	.sheet-close { font-size: $font-subhead; color: var(--accent-text); font-weight: 600; }
}

.picker-search {
	display: flex;
	align-items: center;
	gap: 10rpx;
	background: $color-fill;
	border-radius: $radius-md;
	padding: 0 $spacing-md;
	height: 76rpx;
	margin-bottom: $spacing-sm;
	.picker-search-input { flex: 1; font-size: $font-subhead; color: $color-label; }
}

.cat-scroll { width: 100%; white-space: nowrap; margin-bottom: $spacing-sm; }
.cat-row { display: inline-flex; flex-wrap: nowrap; width: max-content; gap: 10rpx; padding: 4rpx 0; }
.cat-pill {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	white-space: nowrap;
	padding: 10rpx 24rpx;
	border-radius: $radius-full;
	background: $color-fill;
	font-size: $font-caption1;
	line-height: 1.25;
	color: $color-label-secondary;
	&.active { background: var(--accent-fill); color: #ffffff; font-weight: 600; }
}

.picker-list {
	max-height: 54vh;
}

.picker-item {
	display: flex;
	justify-content: space-between;
	align-items: center;
	padding: $spacing-md 4rpx;
	border-bottom: 0.5rpx solid $color-separator;
	.pi-name { display: block; font-size: $font-subhead; font-weight: 600; color: $color-label; }
	.pi-cat { display: block; font-size: 22rpx; color: $color-label-quaternary; margin-top: 2rpx; }
	.pi-add { font-size: $font-footnote; font-weight: 600; color: var(--accent-text); }
}

.custom-ex-box {
	margin-top: $spacing-lg;
	padding: $spacing-md;
	background: $color-fill;
	border-radius: $radius-md;
	.custom-ex-title { display: block; font-size: $font-caption1; color: $color-label-tertiary; margin-bottom: 10rpx; }
	.custom-ex-row { display: flex; gap: 10rpx; }
	.custom-ex-input {
		flex: 1;
		height: 72rpx;
		background: $color-bg-elevated;
		border-radius: $radius-sm;
		padding: 0 $spacing-md;
		font-size: $font-subhead;
		color: $color-label;
	}
	.custom-ex-btn {
		padding: 0 22rpx;
		height: 72rpx;
		border-radius: $radius-sm;
		background: var(--accent-fill);
		display: flex;
		align-items: center;
		text { font-size: $font-caption1; font-weight: 600; color: #ffffff; }
	}
}

// --- Save Template Modal ---
.tpl-modal {
	align-self: center;
	width: 88%;
	max-width: 600rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-xl;
}

.tpl-modal-title { display: block; font-size: $font-headline; font-weight: 700; color: $color-label; }
.tpl-modal-desc { display: block; font-size: $font-caption1; color: $color-label-tertiary; margin-top: 6rpx; margin-bottom: $spacing-md; }
.tpl-name-input {
	width: 100%;
	height: 84rpx;
	background: $color-fill;
	border-radius: $radius-md;
	padding: 0 $spacing-md;
	font-size: $font-body;
	color: $color-label;
	box-sizing: border-box;
	margin-bottom: $spacing-lg;
}
.tpl-modal-actions { display: flex; gap: $spacing-sm; }
.tpl-modal-btn {
	flex: 1;
	height: 84rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;
	&.cancel { background: $color-fill; color: $color-label-secondary; }
	&.confirm { background: var(--accent-fill); color: #ffffff; }
}

// --- Summary Modal ---
.summary-dialog {
	align-self: center;
	width: 90%;
	max-width: 640rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-xl;
	text-align: center;
}

.summary-badge-wrap {
	width: 104rpx;
	height: 104rpx;
	border-radius: 50%;
	background: rgba(255, 149, 0, 0.14);
	display: flex;
	align-items: center;
	justify-content: center;
	margin: 0 auto $spacing-md;
}

.summary-title { display: block; font-size: $font-title2; font-weight: 700; color: $color-label; }
.summary-sub { display: block; font-size: $font-footnote; color: $color-label-tertiary; margin-top: 6rpx; margin-bottom: $spacing-lg; }

.summary-kpi-grid {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 10rpx;
	margin-bottom: $spacing-md;
}

.kpi-box {
	background: $color-fill;
	border-radius: $radius-md;
	padding: $spacing-md 8rpx;
	.kpi-val { display: block; font-size: $font-subhead; font-weight: 700; color: $color-label; }
	.kpi-label { display: block; font-size: 20rpx; color: $color-label-quaternary; margin-top: 4rpx; }
}

.pr-celebrate {
	background: rgba(255, 149, 0, 0.1);
	border-radius: $radius-md;
	padding: $spacing-md;
	text-align: left;
	margin-bottom: $spacing-md;
	.pr-celebrate-title { display: block; font-size: $font-footnote; font-weight: 700; color: $color-orange; margin-bottom: 8rpx; }
	.pr-line { display: flex; justify-content: space-between; align-items: center; padding: 4rpx 0; }
	.pr-name { font-size: $font-caption1; font-weight: 600; color: $color-label; }
	.pr-detail { font-size: 22rpx; color: $color-label-secondary; }
}

.summary-btn-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 12rpx;
}

.sum-btn {
	height: 84rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 8rpx;
	font-size: $font-footnote;
	font-weight: 600;
	@include press-effect;

	&.poster { background: var(--accent-fill); color: #ffffff; grid-column: span 2; }
	&.update-tpl { background: #34C759; color: #ffffff; }
	&.secondary { background: var(--accent-tint); color: var(--accent-text); }
	&.done { background: $color-fill; color: $color-label; grid-column: span 2; }
}

// --- v2.7 Xunji Pro Enhancements ---
.unit-pill.rpe-on {
	background: rgba(175, 82, 222, 0.16) !important;
	color: #AF52DE !important;
}

.superset-tag {
	font-size: 20rpx;
	font-weight: 700;
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
}

.ex-hist-link {
	font-size: 20rpx;
	color: var(--accent-text);
	font-weight: 600;
	margin-left: 4rpx;
}

.pinned-memo {
	display: flex;
	align-items: flex-start;
	gap: 10rpx;
	background: var(--yellow-tint);
	border-left: 6rpx solid var(--yellow);
	border-radius: 12rpx;
	padding: 10rpx 14rpx;
	margin-bottom: 10rpx;
}

.pinned-memo-tag {
	font-size: 18rpx;
	font-weight: 700;
	color: var(--yellow);
	background: var(--yellow-tint);
	padding: 2rpx 8rpx;
	border-radius: 8rpx;
	flex-shrink: 0;
}

.pinned-memo-text {
	font-size: 22rpx;
	color: $color-label;
	line-height: 1.4;
}

.ex-note-bar {
	margin-bottom: 10rpx;
}

.ex-note-input {
	width: 100%;
	height: 68rpx;
	background: $color-fill;
	border-radius: 14rpx;
	padding: 0 18rpx;
	font-size: 24rpx;
	color: $color-label;
	box-sizing: border-box;
}

.ex-toolbar {
	flex-wrap: nowrap;
	gap: 8rpx;
}

.tool-btn {
	&.icon-only {
		padding: 6rpx 12rpx;
	}
	&.push-right {
		margin-left: auto;
	}
	&.active {
		background: var(--yellow-tint);
		text { color: var(--yellow); font-weight: 600; }
	}
	&.superset {
		background: var(--purple-tint);
		text { color: var(--purple); font-weight: 600; }
	}
}

.col-rpe {
	width: 84rpx;
	padding: 0 4rpx;
	flex-shrink: 0;
}

.set-table-head.with-rpe,
.set-row.with-rpe {
	.col-prev { width: 108rpx; }
	.col-reps { width: 102rpx; }
}

.set-cell-btn {
	width: 100%;
	height: 68rpx;
	background: $color-fill;
	border-radius: $radius-sm;
	display: flex;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
	border: 2rpx solid transparent;
	transition: border-color 0.15s ease, background 0.15s ease;

	text {
		font-size: $font-headline;
		font-weight: 700;
		color: $color-label;
	}

	&.empty text {
		color: $color-label-quaternary;
	}

	&.focused {
		border-color: var(--accent-fill);
		background: $color-bg-elevated;
		box-shadow: 0 0 0 4rpx var(--accent-tint);
	}

	&.rpe-btn {
		text {
			font-size: 24rpx;
			color: $color-label-tertiary;
		}
		&.hasVal {
			background: rgba(175, 82, 222, 0.14);
			text { color: #AF52DE; }
		}
	}
}

.rest-floating.raised {
	bottom: calc(536rpx + env(safe-area-inset-bottom));
}

.recent-ex-wrap {
	margin-bottom: $spacing-sm;
}

.recent-ex-label {
	display: block;
	font-size: 20rpx;
	font-weight: 600;
	color: $color-label-tertiary;
	margin-bottom: 8rpx;
}

.recent-ex-scroll {
	width: 100%;
	white-space: nowrap;
}

.recent-ex-row {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: 8rpx;
	padding: 2rpx 0;
}

.recent-ex-chip {
	display: inline-flex;
	align-items: center;
	flex-shrink: 0;
	white-space: nowrap;
	padding: 8rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 22rpx;
	font-weight: 600;
	&.selected {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.picker-item.selected {
	background: var(--accent-tint);
	border-radius: 14rpx;
	padding-left: 14rpx;
	padding-right: 14rpx;
}

.pi-main {
	flex: 1;
	min-width: 0;
	padding-right: 12rpx;
}

.pi-name-row {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.pi-custom-tag {
	padding: 2rpx 10rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 20rpx;
	font-weight: 600;
	flex-shrink: 0;
}

.pi-right-actions {
	display: flex;
	align-items: center;
	gap: 14rpx;
	flex-shrink: 0;
}

.pi-del-btn {
	font-size: 22rpx;
	font-weight: 600;
	color: $color-red;
	padding: 6rpx 12rpx;
	border-radius: 999rpx;
	background: rgba(255, 59, 48, 0.1);
}

.pi-check {
	width: 52rpx;
	height: 52rpx;
	border-radius: 50%;
	background: $color-fill;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	text { font-size: 26rpx; font-weight: 700; color: var(--accent-text); }
	&.checked {
		background: var(--accent-fill);
		text { color: #ffffff; }
	}
}

.picker-confirm-bar {
	padding-top: $spacing-sm;
	border-top: 0.5rpx solid $color-separator;
}

.picker-confirm-btn {
	@include primary-button;
	text {
		color: #ffffff;
		font-size: $font-subhead;
		font-weight: 600;
	}
}

.finish-opt-stack {
	display: flex;
	flex-direction: column;
	gap: 12rpx;
}

.finish-opt-btn {
	height: 84rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;
	text { font-size: $font-subhead; font-weight: 600; }

	&.primary {
		background: var(--accent-fill);
		text { color: #ffffff; }
	}
	&.secondary {
		background: var(--accent-tint);
		text { color: var(--accent-text); }
	}
	&.cancel {
		background: $color-fill;
		text { color: $color-label-secondary; }
	}
}

// --- Immersive Focus Cockpit Styles ---
.cockpit-meta-bar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: 16rpx;
}

.cockpit-title-input {
	flex: 1;
	min-width: 0;
	font-size: 32rpx;
	font-weight: 700;
	color: #F8FAFC;
}

.cockpit-meta-right {
	display: flex;
	align-items: center;
	gap: 8rpx;
	flex-shrink: 0;
}

.cockpit-kpi {
	font-size: 22rpx;
	font-weight: 600;
	color: #94A3B8;
}

.cockpit-kpi-sep {
	font-size: 20rpx;
	color: #475569;
}

.cockpit-date {
	padding: 6rpx 14rpx;
	border-radius: 999rpx;
	background: rgba(255, 255, 255, 0.08);
	color: #CBD5E1;
	font-size: 21rpx;
	font-weight: 600;
}

.step-scroll {
	width: 100%;
	margin-bottom: 18rpx;
}

.step-row {
	display: inline-flex;
	flex-wrap: nowrap;
	align-items: center;
	gap: 12rpx;
	width: max-content;
	padding-right: 12rpx;
}

.step-chip {
	display: inline-flex;
	align-items: center;
	gap: 8rpx;
	flex-shrink: 0;
	white-space: nowrap;
	padding: 12rpx 20rpx;
	border-radius: 999rpx;
	background: #141923;
	border: 1.5rpx solid rgba(255, 255, 255, 0.08);
	@include press-effect;

	&.active {
		background: rgba(59, 130, 246, 0.22);
		border-color: #3B82F6;
		.step-idx { background: #3B82F6; color: #ffffff; }
		.step-name { color: #ffffff; }
		.step-cnt { color: #93C5FD; }
	}
	&.completed {
		background: rgba(48, 209, 88, 0.14);
		border-color: rgba(48, 209, 88, 0.4);
		.step-idx { background: #30D158; color: #052E16; }
		.step-name { color: #BBF7D0; }
		.step-cnt { color: #86EFAC; }
	}
	&.add-step {
		border-style: dashed;
		border-color: rgba(148, 163, 184, 0.35);
		background: transparent;
	}
}

.step-idx {
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.1);
	color: #CBD5E1;
	font-size: 20rpx;
	font-weight: 700;
	text-align: center;
	line-height: 34rpx;
}

.step-name {
	font-size: 24rpx;
	font-weight: 600;
	color: #CBD5E1;
	max-width: 200rpx;
	overflow: hidden;
	text-overflow: ellipsis;
}

.step-cnt {
	font-size: 20rpx;
	font-weight: 600;
	color: #64748B;
}

.step-add-text {
	font-size: 23rpx;
	font-weight: 600;
	color: #60A5FA;
}

.cockpit-card {
	background: #141923;
	border: 1rpx solid rgba(255, 255, 255, 0.08);
	border-radius: 28rpx;
	padding: 26rpx 24rpx;
}

.ck-header {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: 14rpx;
	margin-bottom: 16rpx;
}

.ck-title-block {
	flex: 1;
	min-width: 0;
}

.ck-name-row {
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: 10rpx;
}

.ck-name {
	font-size: 38rpx;
	font-weight: 800;
	color: #F8FAFC;
	line-height: 1.2;
}

.ck-sub-row {
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: 8rpx;
	margin-top: 8rpx;
}

.ck-cat,
.ck-vol,
.ck-sub-sep {
	font-size: 22rpx;
	color: #94A3B8;
}

.ck-pr {
	font-size: 22rpx;
	font-weight: 700;
	color: #FBBF24;
}

.ck-archive-link {
	font-size: 22rpx;
	font-weight: 600;
	color: #60A5FA;
	margin-left: 4rpx;
}

.ck-tut-link {
	padding: 3rpx 12rpx;
	border-radius: 999rpx;
	background: rgba(48, 209, 88, 0.18);
	color: #4ADE80;
	font-size: 21rpx;
	font-weight: 700;
	margin-left: 6rpx;
}

.ex-tut-link {
	padding: 3rpx 12rpx;
	border-radius: 999rpx;
	background: var(--green-tint);
	color: $color-green;
	font-size: 20rpx;
	font-weight: 700;
	flex-shrink: 0;
}

.pi-equip-tag {
	padding: 2rpx 10rpx;
	border-radius: 999rpx;
	background: $color-fill;
	color: $color-label-secondary;
	font-size: 20rpx;
	font-weight: 600;
	flex-shrink: 0;
}

.pi-tut-btn {
	font-size: 22rpx;
	font-weight: 700;
	color: var(--accent-text);
	padding: 6rpx 14rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
}

.ck-header-right {
	display: flex;
	align-items: center;
	gap: 10rpx;
	flex-shrink: 0;
}

.ck-rest-pill {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 10rpx 16rpx;
	border-radius: 999rpx;
	background: rgba(59, 130, 246, 0.16);
	text { font-size: 22rpx; font-weight: 700; color: #93C5FD; }
}

.ck-more-btn {
	width: 56rpx;
	height: 56rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.08);
	display: flex;
	align-items: center;
	justify-content: center;
	text { color: #CBD5E1; font-size: 26rpx; font-weight: 700; letter-spacing: 2rpx; }
}

.ck-pinned-memo {
	display: flex;
	align-items: flex-start;
	gap: 10rpx;
	background: rgba(255, 204, 0, 0.1);
	border: 1rpx solid rgba(255, 204, 0, 0.25);
	border-radius: 14rpx;
	padding: 12rpx 16rpx;
	margin-bottom: 14rpx;
}

.ck-memo-tag {
	padding: 2rpx 10rpx;
	border-radius: 8rpx;
	background: rgba(255, 204, 0, 0.22);
	color: #FDE047;
	font-size: 20rpx;
	font-weight: 700;
	flex-shrink: 0;
}

.ck-memo-text {
	font-size: 23rpx;
	color: #FEF08A;
	line-height: 1.4;
}

.ck-note-bar {
	margin-bottom: 14rpx;
}

.ck-note-input {
	width: 100%;
	height: 68rpx;
	padding: 0 18rpx;
	border-radius: 14rpx;
	background: rgba(255, 255, 255, 0.07);
	color: #F8FAFC;
	font-size: 24rpx;
	box-sizing: border-box;
}

.ck-toolbar {
	display: flex;
	flex-wrap: wrap;
	gap: 10rpx;
	margin-bottom: 18rpx;
}

.ck-tool-btn {
	padding: 10rpx 18rpx;
	border-radius: 999rpx;
	background: rgba(255, 255, 255, 0.08);
	text { font-size: 22rpx; font-weight: 600; color: #CBD5E1; }
	&.active,
	&.superset {
		background: rgba(59, 130, 246, 0.24);
		text { color: #93C5FD; }
	}
	&.danger {
		background: rgba(239, 68, 68, 0.18);
		text { color: #FCA5A5; }
	}
}

// --- Spotlight Current Set Stage ---
.spotlight-stage {
	background: linear-gradient(180deg, #1B2333 0%, #151C28 100%);
	border: 1.5rpx solid rgba(59, 130, 246, 0.35);
	border-radius: 24rpx;
	padding: 22rpx;
	margin-bottom: 24rpx;
	&.is-done {
		border-color: rgba(48, 209, 88, 0.45);
	}
}

.spot-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	flex-wrap: wrap;
	gap: 10rpx;
	margin-bottom: 18rpx;
}

.spot-left-tags {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.spot-set-pill {
	padding: 6rpx 16rpx;
	border-radius: 999rpx;
	background: rgba(59, 130, 246, 0.22);
	text { font-size: 22rpx; font-weight: 700; color: #93C5FD; }
	&.type-warmup {
		background: rgba(255, 159, 10, 0.22);
		text { color: #FDBA74; }
	}
	&.type-dropset {
		background: rgba(168, 85, 247, 0.24);
		text { color: #D8B4FE; }
	}
	&.type-failure {
		background: rgba(239, 68, 68, 0.24);
		text { color: #FCA5A5; }
	}
}

.spot-pr-chip {
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
	background: linear-gradient(135deg, #F59E0B, #FBBF24);
	color: #1C1917;
	font-size: 20rpx;
	font-weight: 800;
}

.spot-prev-pill {
	padding: 6rpx 14rpx;
	border-radius: 999rpx;
	background: rgba(255, 255, 255, 0.08);
	@include press-effect;
	text { font-size: 21rpx; font-weight: 600; color: #CBD5E1; }
}

.spot-metrics {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 16rpx;
	margin-bottom: 18rpx;
}

.spot-box {
	background: rgba(10, 13, 20, 0.6);
	border: 1.5rpx solid rgba(255, 255, 255, 0.08);
	border-radius: 20rpx;
	padding: 16rpx 14rpx 14rpx;
	text-align: center;
	&.focused {
		border-color: #3B82F6;
		box-shadow: 0 0 0 3rpx rgba(59, 130, 246, 0.2);
	}
}

.spot-box-label {
	display: block;
	font-size: 22rpx;
	font-weight: 600;
	color: #94A3B8;
}

.spot-val-tap {
	padding: 10rpx 0 14rpx;
}

.spot-big-num {
	font-size: 64rpx;
	font-weight: 800;
	color: #FFFFFF;
	line-height: 1.05;
	letter-spacing: -1rpx;
}

.spot-steppers {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 10rpx;
}

.spot-step-btn {
	height: 60rpx;
	border-radius: 14rpx;
	background: rgba(255, 255, 255, 0.1);
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;
	text {
		font-size: 25rpx;
		font-weight: 700;
		color: #E2E8F0;
	}
}

.spot-rpe-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: 18rpx;
}

.spot-rpe-label {
	font-size: 22rpx;
	font-weight: 600;
	color: #94A3B8;
}

.spot-rpe-chips {
	display: flex;
	gap: 8rpx;
}

.spot-rpe-chip {
	padding: 8rpx 16rpx;
	border-radius: 999rpx;
	background: rgba(255, 255, 255, 0.08);
	color: #CBD5E1;
	font-size: 22rpx;
	font-weight: 700;
	&.active {
		background: #3B82F6;
		color: #ffffff;
	}
}

.spot-main-cta {
	height: 98rpx;
	border-radius: 22rpx;
	background: linear-gradient(135deg, #2563EB, #3B82F6);
	box-shadow: 0 12rpx 28rpx rgba(37, 99, 235, 0.38);
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 10rpx;
	@include press-effect;
	text {
		font-size: 30rpx;
		font-weight: 700;
		color: #ffffff;
	}
	&.next-ex {
		background: linear-gradient(135deg, #0284C7, #2563EB);
	}
	&.all-done {
		background: linear-gradient(135deg, #16A34A, #22C55E);
		box-shadow: 0 12rpx 28rpx rgba(34, 197, 94, 0.35);
	}
}

.ck-sets-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: 12rpx;
}

.ck-sets-title {
	font-size: 22rpx;
	font-weight: 600;
	color: #94A3B8;
}

.ck-sets-quick {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.ck-q-btn {
	padding: 6rpx 14rpx;
	border-radius: 999rpx;
	background: rgba(255, 255, 255, 0.08);
	color: #CBD5E1;
	font-size: 21rpx;
	font-weight: 600;
	&.primary {
		background: rgba(59, 130, 246, 0.22);
		color: #93C5FD;
	}
}

.ck-set-list {
	display: flex;
	flex-direction: column;
	gap: 10rpx;
}

.ck-set-row {
	display: flex;
	align-items: center;
	gap: 14rpx;
	padding: 14rpx 16rpx;
	border-radius: 16rpx;
	background: rgba(255, 255, 255, 0.04);
	border: 1.5rpx solid transparent;
	@include press-effect;

	&.active {
		background: rgba(59, 130, 246, 0.14);
		border-color: rgba(59, 130, 246, 0.65);
	}
	&.done {
		background: rgba(48, 209, 88, 0.08);
	}
}

.ck-set-badge {
	width: 48rpx;
	height: 48rpx;
	border-radius: 12rpx;
	background: rgba(255, 255, 255, 0.1);
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	text { font-size: 22rpx; font-weight: 700; color: #E2E8F0; }
	&.type-warmup { background: rgba(255, 159, 10, 0.24); text { color: #FDBA74; } }
	&.type-dropset { background: rgba(168, 85, 247, 0.24); text { color: #D8B4FE; } }
	&.type-failure { background: rgba(239, 68, 68, 0.24); text { color: #FCA5A5; } }
}

.ck-set-val {
	flex: 1;
	font-size: 28rpx;
	font-weight: 700;
	color: #F8FAFC;
}

.ck-set-rpe {
	font-size: 21rpx;
	font-weight: 600;
	color: #93C5FD;
	background: rgba(59, 130, 246, 0.18);
	padding: 4rpx 10rpx;
	border-radius: 8rpx;
}

.ck-set-check {
	width: 52rpx;
	height: 52rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.08);
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	&.checked {
		background: #30D158;
	}
}

// --- Full-List Mode Declutter Helpers ---
.more-tool-pill {
	padding: 8rpx 16rpx;
	border-radius: 999rpx;
	background: $color-fill;
	@include press-effect;
	text { font-size: 24rpx; font-weight: 700; color: $color-label-secondary; letter-spacing: 2rpx; }
	&.active {
		background: var(--accent-tint);
		text { color: var(--accent-text); }
	}
}

.set-row.next-up {
	background: var(--accent-tint);
	border-radius: 14rpx;
}

// --- Enhanced Floating Rest Progress Bar ---
.rest-floating {
	display: block;
	overflow: hidden;
	padding: 0;
	&.dark {
		background: rgba(20, 25, 35, 0.94);
		border-color: rgba(59, 130, 246, 0.35);
		.rest-title { color: #94A3B8; }
		.rest-time { color: #F8FAFC; }
		.rest-ctrl-btn {
			background: rgba(255, 255, 255, 0.1);
			color: #E2E8F0;
			&.skip { background: #3B82F6; color: #ffffff; }
		}
	}
}

.rest-floating-inner {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: 18rpx 22rpx;
}

.rest-mini-track {
	height: 6rpx;
	background: rgba(142, 142, 147, 0.16);
}

.rest-mini-fill {
	height: 100%;
	background: linear-gradient(90deg, #3B82F6, #30D158);
	transition: width 0.5s linear;
}

.routine-split-scroll {
	width: 100%;
	white-space: nowrap;
	margin-bottom: 14rpx;
}

.routine-split-row {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: 10rpx;
}

.routine-split-pill {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	white-space: nowrap;
	padding: 8rpx 20rpx;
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

.ck-overload-bar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 14rpx;
	padding: 16rpx 20rpx;
	margin-bottom: 18rpx;
	border-radius: 22rpx;
	background: linear-gradient(135deg, rgba(48, 209, 88, 0.16), rgba(59, 130, 246, 0.14));
	border: 1rpx solid rgba(48, 209, 88, 0.32);
	@include press-effect;
}

.ck-ov-left {
	display: flex;
	flex-direction: column;
	gap: 4rpx;
	min-width: 0;
}

.ck-ov-tag {
	font-size: 20rpx;
	font-weight: 700;
	color: #4ADE80;
	letter-spacing: 0.5rpx;
}

.ck-ov-label {
	font-size: 26rpx;
	font-weight: 700;
	color: #F8FAFC;
}

.ck-ov-reason {
	font-size: 20rpx;
	color: #94A3B8;
}

.ck-ov-btn {
	flex-shrink: 0;
	padding: 10rpx 22rpx;
	border-radius: 999rpx;
	background: #22C55E;
	text {
		font-size: 22rpx;
		font-weight: 700;
		color: #052E16;
	}
}

.ex-overload-bar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	padding: 12rpx 18rpx;
	margin-bottom: 14rpx;
	border-radius: $radius-md;
	background: rgba(52, 199, 89, 0.1);
	border: 1rpx solid rgba(52, 199, 89, 0.22);
	@include press-effect;
}

.ex-ov-left {
	display: flex;
	align-items: center;
	gap: 10rpx;
	min-width: 0;
}

.ex-ov-tag {
	flex-shrink: 0;
	font-size: 20rpx;
	font-weight: 700;
	color: #1B8A3C;
	background: rgba(52, 199, 89, 0.18);
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
}

.ex-ov-text {
	font-size: 23rpx;
	font-weight: 600;
	color: $color-label;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.ex-ov-apply {
	flex-shrink: 0;
	font-size: 22rpx;
	font-weight: 700;
	color: #ffffff;
	background: #34C759;
	padding: 6rpx 18rpx;
	border-radius: 999rpx;
}
</style>
