import { describe, it, expect } from 'vitest'
import { SHARE_IMAGE_URL, SHARE_PRESETS, getShareAppMessage, getShareTimeline } from '../share'

describe('share config helpers', () => {
	it('returns valid WeChat share payloads for every preset', () => {
		const keys = Object.keys(SHARE_PRESETS)
		expect(keys.length).toBeGreaterThanOrEqual(7)

		for (const key of keys) {
			const msg = getShareAppMessage(key)
			expect(msg.title).toBeTruthy()
			expect(msg.title.length).toBeLessThanOrEqual(30)
			expect(msg.path.startsWith('/pages/')).toBe(true)
			expect(msg.imageUrl).toBe(SHARE_IMAGE_URL)

			const timeline = getShareTimeline(key)
			expect(timeline.title).toBeTruthy()
			expect(timeline.title.length).toBeLessThanOrEqual(36)
			expect(timeline.imageUrl).toBe(SHARE_IMAGE_URL)
			expect(typeof timeline.query).toBe('string')
		}
	})

	it('falls back to home preset for unknown keys and respects overrides', () => {
		const fallback = getShareAppMessage('unknown_page')
		expect(fallback.path).toBe('/pages/index/index')
		expect(fallback.title).toBe(SHARE_PRESETS.home.title)

		const custom = getShareAppMessage('workout', { title: '自定义标题', path: '/pages/workout/add' })
		expect(custom.title).toBe('自定义标题')
		expect(custom.path).toBe('/pages/workout/add')
		expect(custom.imageUrl).toBe(SHARE_IMAGE_URL)
	})

	it('avoids audit-sensitive AI wording and absolute ad claims across all share presets', () => {
		const forbidden = [/ai/i, /大模型/, /神器/, /第一/, /最佳/, /全网唯一/]
		for (const preset of Object.values(SHARE_PRESETS)) {
			const combined = `${preset.title} ${preset.timelineTitle}`
			for (const pattern of forbidden) {
				expect(combined).not.toMatch(pattern)
			}
		}
	})
})
