export const DEFAULT_MCP_URL = 'https://api.bodysynclab.fun/api/mcp'

/**
 * 构建可直接粘贴进 Claude / Cursor / Antigravity 等客户端的 MCP JSON 配置
 * @param {string} rawToken
 * @param {string} [mcpUrl]
 */
export function buildMcpClientConfig(rawToken, mcpUrl = DEFAULT_MCP_URL) {
	const url = (mcpUrl || DEFAULT_MCP_URL).trim()
	const token = (rawToken || '').trim()
	return JSON.stringify(
		{
			mcpServers: {
				'vital-fitness': {
					url,
					headers: {
						Authorization: `Bearer ${token || 'YOUR_VF_LIVE_TOKEN'}`
					}
				}
			}
		},
		null,
		2
	)
}
