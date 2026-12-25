package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Model Context Protocol (MCP) server bridge and tool inspection",
	Long:  `Connect local AI editors (Claude Desktop, Cursor, VS Code, Windsurf, Zed) to your Codedock instance via stdio or inspect available MCP tools.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runMCPStdioBridge()
	},
}

var mcpServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run a stdio JSON-RPC 2.0 bridge to the remote Codedock MCP server",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runMCPStdioBridge()
	},
}

var mcpStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Display MCP server capabilities and transport status",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		status, err := c.GetMCPStatus()
		if err != nil {
			return fmt.Errorf("error retrieving MCP status: %w", err)
		}
		baseURL := strings.TrimRight(c.BaseURL, "/")
		if flagJSON {
			return outputJSON(map[string]any{
				"status":       status,
				"httpEndpoint": baseURL + "/api/mcp",
				"sseEndpoint":  baseURL + "/api/mcp/sse",
			})
		}
		fmt.Printf("Server:           %s (%s)\n", status.ServerName, status.ServerVersion)
		fmt.Printf("Protocol Version: %s\n", status.ProtocolVersion)
		fmt.Printf("Enabled:          %v\n", status.Enabled)
		fmt.Printf("Tools Available:  %d\n", status.ToolCount)
		fmt.Printf("Prompts:          %d\n", status.PromptCount)
		fmt.Printf("Endpoint (HTTP):  %s/api/mcp\n", baseURL)
		fmt.Printf("Endpoint (SSE):   %s/api/mcp/sse\n", baseURL)
		return nil
	},
}

var mcpToolsCmd = &cobra.Command{
	Use:   "tools",
	Short: "List all MCP tools exposed by the connected Codedock instance",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		tools, err := c.ListMCPTools()
		if err != nil {
			return fmt.Errorf("error listing MCP tools: %w", err)
		}
		if flagJSON {
			return outputJSON(tools)
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "TOOL\tCATEGORY\tMETHOD\tDESCRIPTION")
		for _, t := range tools {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", t.Name, t.Category, t.Method, t.Description)
		}
		return w.Flush()
	},
}

func runMCPStdioBridge() error {
	c, err := getClient()
	if err != nil {
		return err
	}
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		respBytes, err := c.SendMCPJSONRPC(line)
		if err != nil {
			errResp := fmt.Sprintf(`{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":%q}}`, err.Error())
			fmt.Fprintln(os.Stdout, errResp)
			continue
		}
		if len(respBytes) > 0 {
			fmt.Fprintln(os.Stdout, string(bytes.TrimSpace(respBytes)))
		}
	}
	return scanner.Err()
}

func init() {
	mcpCmd.AddCommand(mcpServeCmd)
	mcpCmd.AddCommand(mcpStatusCmd)
	mcpCmd.AddCommand(mcpToolsCmd)
	rootCmd.AddCommand(mcpCmd)
}
