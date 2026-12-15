<template>
	<view class="trend-chart-wrap">
		<image
			v-if="svgUri"
			class="trend-chart-img"
			:src="svgUri"
			mode="widthFix"
			aria-hidden="true"
		/>
	</view>
</template>

<script setup>
import { computed } from 'vue'
import { buildLineChartSvg } from '../utils/statsChart'

const props = defineProps({
	points: {
		type: Array,
		default: () => []
	},
	color: {
		type: String,
		default: '#FA114F'
	},
	unit: {
		type: String,
		default: ''
	},
	height: {
		type: Number,
		default: 260
	},
	targetValue: {
		type: Number,
		default: 0
	},
	targetLabel: {
		type: String,
		default: ''
	},
	targetColor: {
		type: String,
		default: '#FF9500'
	}
})

const svgUri = computed(() =>
	buildLineChartSvg(props.points, {
		color: props.color,
		unit: props.unit,
		height: props.height,
		targetLine: props.targetValue > 0
			? { value: props.targetValue, label: props.targetLabel, color: props.targetColor }
			: null
	})
)
</script>

<style lang="scss" scoped>
.trend-chart-wrap {
	width: 100%;
}

.trend-chart-img {
	width: 100%;
	display: block;
}
</style>
