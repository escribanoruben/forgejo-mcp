package tools

import (
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Flujo de confirmación (SEP-2322, protocol 2026-07-28):
//
// 1ª invocación de la tool (sin InputResponses): se devuelve un resultado
// input_required con la elicitation (ElicitParams). El cliente (o el
// middleware del SDK para clientes antiguos) la muestra al usuario y
// REINVOCA la tool con InputResponses["confirm"] = ElicitResult.
//
// 2ª invocación: se lee la respuesta y solo entonces se ejecuta la
// operación destructiva.

const confirmID = "confirm"

// confirmSchema define la respuesta esperada de la elicitation.
func confirmSchema() any {
	return &jsonschema.Schema{
		Type: "object",
		Properties: map[string]*jsonschema.Schema{
			"confirm": {
				Type:        "string",
				Enum:        []any{"yes", "no"},
				Description: "Responde \"yes\" para confirmar la operación",
			},
		},
		Required: []string{"confirm"},
	}
}

// confirmRequest devuelve el resultado input_required que pide la
// confirmación al usuario.
func confirmRequest(summary string) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		InputRequests: mcp.InputRequestMap{
			confirmID: &mcp.ElicitParams{
				Mode:            "form",
				Message:         summary,
				RequestedSchema: confirmSchema(),
			},
		},
	}, nil, nil
}

// confirmResponse interpreta la respuesta de la elicitation en la
// reinvocación. retry=false significa que no hay respuesta (1ª invocación).
func confirmResponse(req *mcp.CallToolRequest) (approved bool, action string, retry bool, err error) {
	resp, found := req.Params.InputResponses[confirmID]
	if !found {
		return false, "", false, nil
	}
	er, isElicit := resp.(*mcp.ElicitResult)
	if !isElicit {
		return false, "", true, fmt.Errorf("respuesta de elicitation inesperada: %T", resp)
	}
	if er.Action != "accept" {
		return false, er.Action, true, nil
	}
	confirm, _ := er.Content["confirm"].(string)
	return confirm == "yes", "accept", true, nil
}

// refuseCancel es la respuesta estándar cuando la elicitation no se aprueba.
func refuseCancel(action string) (*mcp.CallToolResult, any, error) {
	if action == "" {
		action = "sin respuesta"
	}
	return textResult(map[string]any{"status": "cancelled", "elicitation": action})
}
