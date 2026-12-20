/**
 * 微信小程序转发与朋友圈分享配置
 * 统一管理各核心页面分享标题、落地路径与 5:4 封面图
 */

export const SHARE_IMAGE_URL = '/static/share-card.png'

export const SHARE_PRESETS = {
	home: {
		title: 'Vital Fitness · 简洁无广告的健身与饮食记录',
		timelineTitle: '微信里直接记力量训练、碳循环和体重，清爽无广告',
		path: '/pages/index/index'
	},
	workout: {
		title: '118+ 动作库与 16 套全分化模板，沉浸式记训练',
		timelineTitle: '全分化模板 + 组间倒计时环 + PR 追踪，微信里练铁很顺手',
		path: '/pages/workout/list'
	},
	workoutPlan: {
		title: '16 套全分化训练计划与自定义模板，一键排好整周',
		timelineTitle: '全身/二/三/四/五分化一键套用，还能自由搭配 118+ 动作模板',
		path: '/pages/workout/plan'
	},
	diet: {
		title: '四餐热量、饮水与三大营养素追踪，清爽无广告',
		timelineTitle: '内置健身食物库与常用餐组合，日常饮食热量和蛋白质一眼看清',
		path: '/pages/diet/list'
	},
	dietPlan: {
		title: '5 套碳循环/减脂饮食模板，按体重自动算克数',
		timelineTitle: '减脂碳循环每天蛋白质和碳水怎么算？按体重一键生成',
		path: '/pages/diet/plan'
	},
	weight: {
		title: '记录体重、围度与目标趋势，身体变化一目了然',
		timelineTitle: '晨起顺手记体重和围度，自动计算 BMI 与目标趋势',
		path: '/pages/weight/list'
	},
	statistics: {
		title: '1RM 力量曲线、肌群容量与 PR 荣誉墙复盘',
		timelineTitle: '把每次训练、1RM 进步和体重变化沉淀成清晰周报与曲线',
		path: '/pages/statistics/index'
	},
	user: {
		title: 'Vital Fitness · 清爽克制的身体状态记录工具',
		timelineTitle: '没广告不推课，内置 TDEE/杠铃片工具的力量训练与饮食记录',
		path: '/pages/index/index'
	}
}

/**
 * 构建微信小程序「转发给朋友」配置
 * @param {keyof typeof SHARE_PRESETS} presetKey
 * @param {Partial<{ title: string, path: string, imageUrl: string }>} [overrides]
 */
export function getShareAppMessage(presetKey = 'home', overrides = {}) {
	const preset = SHARE_PRESETS[presetKey] || SHARE_PRESETS.home
	return {
		title: overrides.title || preset.title,
		path: overrides.path || preset.path,
		imageUrl: overrides.imageUrl || SHARE_IMAGE_URL
	}
}

/**
 * 构建微信小程序「分享到朋友圈」配置
 * @param {keyof typeof SHARE_PRESETS} presetKey
 * @param {Partial<{ title: string, query: string, imageUrl: string }>} [overrides]
 */
export function getShareTimeline(presetKey = 'home', overrides = {}) {
	const preset = SHARE_PRESETS[presetKey] || SHARE_PRESETS.home
	return {
		title: overrides.title || preset.timelineTitle || preset.title,
		query: overrides.query || '',
		imageUrl: overrides.imageUrl || SHARE_IMAGE_URL
	}
}
