package handler

import (
	"net/http"
	"strings"
	"vital-fitness/backend/internal/mcp"
	"vital-fitness/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// MCPHandler 承载标准远程 Streamable HTTP MCP 协议（POST /api/mcp & /mcp）
type MCPHandler struct {
	tokenService *service.APITokenService
	server       *mcp.Server
}

func NewMCPHandler() *MCPHandler {
	return &MCPHandler{
		tokenService: service.NewAPITokenService(),
		server:       mcp.NewServer(mcp.NewServiceBackend()),
	}
}

// Info 返回 MCP 服务端点说明（供探活或直接浏览器访问）
func (h *MCPHandler) Info(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"name":             mcp.ServerName,
		"version":          mcp.ServerVersion,
		"protocol_version": mcp.ProtocolVersion,
		"transport":        "streamable-http",
		"endpoint":         service.DefaultPublicMCP,
		"auth":             "Authorization: Bearer vf_live_<token>",
		"tools_count":      len(h.server.Tools()),
	})
}

// HandleRPC 处理 MCP JSON-RPC 2.0 请求
func (h *MCPHandler) HandleRPC(c *gin.Context) {
	rawToken := extractBearerToken(c.GetHeader("Authorization"))
	if rawToken == "" {
		c.JSON(http.StatusUnauthorized, mcp.JSONRPCResponse{
			JSONRPC: "2.0",
			Error:   &mcp.JSONRPCError{Code: -32001, Message: "Missing Authorization: Bearer vf_live_... token"},
		})
		return
	}

	userID, err := h.tokenService.Authenticate(rawToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, mcp.JSONRPCResponse{
			JSONRPC: "2.0",
			Error:   &mcp.JSONRPCError{Code: -32001, Message: "Invalid or revoked Vital Fitness personal access token"},
		})
		return
	}

	var req mcp.JSONRPCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, mcp.JSONRPCResponse{
			JSONRPC: "2.0",
			Error:   &mcp.JSONRPCError{Code: -32700, Message: "Parse error: invalid JSON-RPC payload"},
		})
		return
	}

	resp, isNotification := h.server.HandleRequest(c.Request.Context(), userID, &req)
	if isNotification {
		c.Status(http.StatusAccepted)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func extractBearerToken(authHeader string) string {
	trimmed := strings.TrimSpace(authHeader)
	if trimmed == "" {
		return ""
	}
	parts := strings.SplitN(trimmed, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
