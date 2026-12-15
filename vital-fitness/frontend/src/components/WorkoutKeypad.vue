<template>
	<view v-if="visible" class="keypad-wrap" @tap.stop>
		<!-- 顶部状态与快捷微调栏 -->
		<view class="kp-topbar">
			<view class="kp-context">
				<text class="kp-field-badge">{{ fieldLabel }}</text>
				<text class="kp-preview tabular-nums">{{ displayPreview }}</text>
			</view>
			<view class="kp-top-actions">
				<text v-if="field === 'weight'" class="kp-tool-chip plate" @tap="$emit('open-plate')">配重</text>
				<text v-if="canCopyPrev" class="kp-tool-chip" @tap="$emit('copy-prev')">同上组</text>
				<text class="kp-tool-chip" @tap="$emit('duplicate-set')">复制</text>
				<text v-if="canDeleteSet" class="kp-tool-chip danger" @tap="$emit('delete-set')">删组</text>
				<text class="kp-tool-chip muted" @tap="$emit('close')">收起</text>
			</view>
		</view>

		<!-- RPE 专属快选栏 -->
		<view v-if="field === 'rpe'" class="kp-rpe-panel">
			<text class="kp-rpe-hint">RPE 自觉用力程度（10 = 力竭，8 = 还能做 2 次）</text>
			<view class="kp-rpe-grid">
				<view
					v-for="r in rpeOptions"
					:key="r"
					class="kp-rpe-btn"
					:class="{ active: Number(value) === r }"
					@tap="selectRpe(r)"
				>
					<text class="tabular-nums">{{ r }}</text>
				</view>
				<view class="kp-rpe-btn clear" @tap="selectRpe('')">
					<text>清除</text>
				</view>
			</view>
			<view class="kp-rpe-footer">
				<view class="kp-action-btn done-wide" @tap="$emit('done-set')">
					<text>完成本组 ✓</text>
				</view>
			</view>
		</view>

		<!-- 重量 / 次数 / 时长 专属数字键盘 -->
		<template v-else>
			<view class="kp-step-bar">
				<text
					v-for="step in stepButtons"
					:key="step.delta"
					class="kp-step-btn tabular-nums"
					:class="{ plus: step.delta > 0 }"
					@tap="$emit('step', step.delta)"
				>{{ step.label }}</text>
			</view>

			<view class="kp-body">
				<view class="kp-digits">
					<view class="kp-key" @tap="pressKey('1')"><text>1</text></view>
					<view class="kp-key" @tap="pressKey('2')"><text>2</text></view>
					<view class="kp-key" @tap="pressKey('3')"><text>3</text></view>
					<view class="kp-key" @tap="pressKey('4')"><text>4</text></view>
					<view class="kp-key" @tap="pressKey('5')"><text>5</text></view>
					<view class="kp-key" @tap="pressKey('6')"><text>6</text></view>
					<view class="kp-key" @tap="pressKey('7')"><text>7</text></view>
					<view class="kp-key" @tap="pressKey('8')"><text>8</text></view>
					<view class="kp-key" @tap="pressKey('9')"><text>9</text></view>
					<view class="kp-key" :class="{ disabled: field !== 'weight' }" @tap="field === 'weight' && pressKey('.')">
						<text>{{ field === 'weight' ? '.' : 'C' }}</text>
					</view>
					<view class="kp-key" @tap="pressKey('0')"><text>0</text></view>
					<view class="kp-key util" @tap="backspace"><text>⌫</text></view>
				</view>

				<view class="kp-side">
					<view class="kp-action-btn clear" @tap="$emit('update:value', '')">
						<text>清空</text>
					</view>
					<view class="kp-action-btn next" @tap="$emit('next-field')">
						<text>{{ nextLabel }}</text>
					</view>
					<view class="kp-action-btn done" @tap="$emit('done-set')">
						<text>完成 ✓</text>
					</view>
				</view>
			</view>
		</template>
	</view>
</template>

<script>
import { RPE_OPTIONS } from '../utils/workoutSession'

export default {
	name: 'WorkoutKeypad',
	props: {
		visible: { type: Boolean, default: false },
		field: { type: String, default: 'weight' }, // 'weight' | 'reps' | 'rpe'
		value: { type: [String, Number], default: '' },
		unit: { type: String, default: 'kg' },
		isTimed: { type: Boolean, default: false },
		canCopyPrev: { type: Boolean, default: false },
		canDeleteSet: { type: Boolean, default: false },
		replaceOnNextInput: { type: Boolean, default: false }
	},
	emits: [
		'update:value',
		'step',
		'next-field',
		'done-set',
		'copy-prev',
		'duplicate-set',
		'delete-set',
		'open-plate',
		'close',
		'input-started'
	],
	data() {
		return {
			rpeOptions: RPE_OPTIONS
		}
	},
	computed: {
		fieldLabel() {
			if (this.field === 'weight') return this.isTimed ? `负重 (${this.unit})` : `重量 (${this.unit})`
			if (this.field === 'rpe') return 'RPE 强度'
			return this.isTimed ? '时长 (秒)' : '次数'
		},
		displayPreview() {
			const v = this.value === '' || this.value === null || this.value === undefined ? '0' : String(this.value)
			if (this.field === 'weight') return `${v} ${this.unit}`
			if (this.field === 'rpe') return v === '0' ? '未填' : `RPE ${v}`
			return this.isTimed ? `${v} 秒` : `${v} 次`
		},
		nextLabel() {
			if (this.field === 'weight') return this.isTimed ? '下一格\n时长' : '下一格\n次数'
			return '下一组'
		},
		stepButtons() {
			if (this.field === 'weight') {
				return this.unit === 'lbs'
					? [
						{ label: '-10', delta: -10 },
						{ label: '-5', delta: -5 },
						{ label: '+5', delta: 5 },
						{ label: '+10', delta: 10 }
					]
					: [
						{ label: '-5', delta: -5 },
						{ label: '-2.5', delta: -2.5 },
						{ label: '+2.5', delta: 2.5 },
						{ label: '+5', delta: 5 }
					]
			}
			if (this.isTimed) {
				return [
					{ label: '-30s', delta: -30 },
					{ label: '-10s', delta: -10 },
					{ label: '+10s', delta: 10 },
					{ label: '+30s', delta: 30 }
				]
			}
			return [
				{ label: '-2', delta: -2 },
				{ label: '-1', delta: -1 },
				{ label: '+1', delta: 1 },
				{ label: '+2', delta: 2 }
			]
		}
	},
	methods: {
		pressKey(k) {
			if (this.field !== 'weight' && k === '.') {
				this.$emit('update:value', '')
				return
			}
			let cur = this.replaceOnNextInput ? '' : String(this.value ?? '')
			if (this.replaceOnNextInput) {
				this.$emit('input-started')
			}
			if (k === '.') {
				if (cur.includes('.')) return
				cur = cur === '' ? '0.' : cur + '.'
			} else {
				if (cur === '0' && k !== '.') {
					cur = k
				} else {
					const next = cur + k
					if (next.length > 6) return
					cur = next
				}
			}
			this.$emit('update:value', cur)
		},
		backspace() {
			const cur = String(this.value ?? '')
			if (!cur) return
			this.$emit('input-started')
			this.$emit('update:value', cur.slice(0, -1))
		},
		selectRpe(val) {
			this.$emit('update:value', val === '' ? '' : String(val))
		}
	}
}
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.keypad-wrap {
	position: fixed;
	left: 0;
	right: 0;
	bottom: 0;
	z-index: 1100;
	background: $color-bg-elevated;
	border-top: 1rpx solid $color-separator;
	box-shadow: 0 -8rpx 32rpx rgba(0, 0, 0, 0.14);
	padding: 12rpx 16rpx calc(16rpx + env(safe-area-inset-bottom));
}

.kp-topbar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 8rpx;
	margin-bottom: 12rpx;
}

.kp-context {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.kp-field-badge {
	font-size: 22rpx;
	font-weight: 600;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 4rpx 12rpx;
	border-radius: 10rpx;
}

.kp-preview {
	font-size: 26rpx;
	font-weight: 700;
	color: $color-label;
}

.kp-top-actions {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.kp-tool-chip {
	padding: 6rpx 14rpx;
	border-radius: 12rpx;
	background: $color-fill;
	color: $color-label-secondary;
	font-size: 22rpx;
	font-weight: 600;
	&.plate {
		background: rgba(175, 82, 222, 0.14);
		color: #AF52DE;
	}
	&.danger {
		background: rgba(255, 59, 48, 0.12);
		color: $color-red;
	}
	&.muted {
		color: $color-label-tertiary;
	}
}

.kp-step-bar {
	display: grid;
	grid-template-columns: repeat(4, 1fr);
	gap: 10rpx;
	margin-bottom: 12rpx;
}

.kp-step-btn {
	height: 64rpx;
	line-height: 64rpx;
	text-align: center;
	border-radius: 14rpx;
	background: $color-fill;
	color: $color-label;
	font-size: 26rpx;
	font-weight: 600;
	&.plus {
		background: var(--accent-tint);
		color: var(--accent-text);
	}
}

.kp-body {
	display: flex;
	gap: 12rpx;
}

.kp-digits {
	flex: 1;
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 10rpx;
}

.kp-key {
	height: 88rpx;
	border-radius: 16rpx;
	background: $color-fill;
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;
	text {
		font-size: 36rpx;
		font-weight: 600;
		color: $color-label;
	}
	&.util text {
		font-size: 32rpx;
		color: $color-label-secondary;
	}
	&.disabled {
		opacity: 0.7;
	}
}

.kp-side {
	width: 156rpx;
	display: flex;
	flex-direction: column;
	gap: 10rpx;
}

.kp-action-btn {
	border-radius: 16rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	text-align: center;
	@include press-effect;

	&.clear {
		height: 88rpx;
		background: $color-fill;
		text { font-size: 26rpx; font-weight: 600; color: $color-label-secondary; }
	}
	&.next {
		height: 112rpx;
		background: var(--accent-tint);
		text { font-size: 24rpx; font-weight: 600; color: var(--accent-text); line-height: 1.25; }
	}
	&.done {
		flex: 1;
		background: $color-green;
		text { font-size: 28rpx; font-weight: 700; color: #ffffff; }
	}
	&.done-wide {
		width: 100%;
		height: 84rpx;
		background: $color-green;
		text { font-size: 28rpx; font-weight: 700; color: #ffffff; }
	}
}

.kp-rpe-panel {
	padding-top: 6rpx;
}

.kp-rpe-hint {
	display: block;
	font-size: 22rpx;
	color: $color-label-tertiary;
	margin-bottom: 14rpx;
}

.kp-rpe-grid {
	display: grid;
	grid-template-columns: repeat(5, 1fr);
	gap: 10rpx;
	margin-bottom: 14rpx;
}

.kp-rpe-btn {
	height: 76rpx;
	border-radius: 14rpx;
	background: $color-fill;
	display: flex;
	align-items: center;
	justify-content: center;
	text { font-size: 28rpx; font-weight: 600; color: $color-label; }
	&.active {
		background: #AF52DE;
		text { color: #ffffff; }
	}
	&.clear text {
		font-size: 24rpx;
		color: $color-label-tertiary;
	}
}
</style>
