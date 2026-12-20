import { describe, it, expect } from 'vitest'
import { DEFAULT_MCP_URL, buildMcpClientConfig } from '../mcpConfig'

describe('buildMcpClientConfig', () => {
	it('produces valid JSON with Bearer authorization header and default endpoint', () => {
		const raw = buildMcpClientConfig('vf_live_123456')
		const parsed = JSON.parse(raw)
		expect(parsed.mcpServers['vital-fitness'].url).toBe(DEFAULT_MCP_URL)
		expect(parsed.mcpServers['vital-fitness'].headers.Authorization).toBe('Bearer vf_live_123456')
	})

	it('respects custom endpoint url and masks empty token with placeholder', () => {
		const raw = buildMcpClientConfig('', 'https://example.com/api/mcp')
		const parsed = JSON.parse(raw)
		expect(parsed.mcpServers['vital-fitness'].url).toBe('https://example.com/api/mcp')
		expect(parsed.mcpServers['vital-fitness'].headers.Authorization).toBe('Bearer YOUR_VF_LIVE_TOKEN')
	})
})
