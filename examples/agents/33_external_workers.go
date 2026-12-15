package agents

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/conductor-sdk/conductor-go/sdk/ai"
	"github.com/conductor-sdk/conductor-go/sdk/ai/tool"
)

// formatResponse renders the case one "key: value" line each, in a fixed order.
// The tool takes named, required fields instead of a free-form object, so every
// run uses the same keys and every SDK prints the same text. That text is part
// of the next LLM request, which playback must match exactly.
func formatResponse(_ context.Context, in formatIn) (string, error) {
	lines := []string{
		"  customer: " + in.Customer,
		"  order_id: " + in.OrderID,
		"  product_id: " + in.ProductID,
		"  cancellation_status: " + in.CancellationStatus,
		"  inventory_status: " + in.InventoryStatus,
		fmt.Sprintf("  quantity_available: %d", in.QuantityAvailable),
	}
	return strings.Join(lines, "\n"), nil
}

// ExternalWorkers is the Python SDK's examples/agents/33_external_workers.py:
// tools whose workers run in another service, declared with tool.External,
// next to a local one. StartExternalWorkers hosts the other service.
func ExternalWorkers(model string) *ai.Agent {
	return &ai.Agent{
		Name:         "support_agent",
		Model:        model,
		Instructions: "You are a customer support agent. Use the available tools to look up customers, check inventory, process orders, and format responses for the customer.",
		Tools: ai.Tools(
			tool.Func("format_response", formatResponse, "Format the case details into a human-readable string."),
			tool.External[customerIn, map[string]any]("get_customer", "Look up customer details from the CRM system."),
			tool.External[inventoryIn, map[string]any]("check_inventory", "Check product availability in a warehouse."),
			tool.External[orderActionIn, map[string]any]("process_order", "Process a customer order. Actions: refund, cancel, update."),
		),
	}
}

func runExternalWorkers(ctx context.Context, rt *ai.Runtime, _ io.Reader, out io.Writer) ([]*ai.AgentResult, error) {
	res, err := run(ctx, rt, ExternalWorkers(Model()),
		"Customer C-1234 wants to cancel order ORD-5678. Look up the customer, check if we have the product in stock, and process the cancellation.", out)
	if err != nil {
		return nil, err
	}
	return []*ai.AgentResult{res}, nil
}
