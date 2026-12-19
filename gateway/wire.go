package gateway

import (
	"encoding/json"
	llmprovider "github.com/snowmerak/llm-provider"
)

func (a *modelAttempt) annotate(object map[string]json.RawMessage) {
	if object == nil {
		return
	}
	var upstream string
	_ = json.Unmarshal(object["model"], &upstream)
	object["model_metadata"] = mustJSON(a.metadata(upstream))
}

func rewriteTopLevelModel(data []byte, a *modelAttempt) []byte {
	model := a.meta.RequestedModel
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return data
	}
	encoded, err := json.Marshal(model)
	if err != nil {
		return data
	}
	a.annotate(object)
	object["model"] = encoded
	result, err := json.Marshal(object)
	if err != nil {
		return data
	}
	return result
}

func rewriteChatResponse(data []byte, model, conversationID string, metadata *llmprovider.ModelRoute) []byte {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return data
	}
	encodedModel, err := json.Marshal(model)
	if err != nil {
		return data
	}
	object["model"] = encodedModel
	object["model_metadata"] = mustJSON(metadata)
	if conversationID != "" {
		encodedConversationID, encodeErr := json.Marshal(conversationID)
		if encodeErr != nil {
			return data
		}
		object["conversation_id"] = encodedConversationID
	}
	result, err := json.Marshal(object)
	if err != nil {
		return data
	}
	return result
}

func rewriteResponseEventModel(data []byte, a *modelAttempt, event string) []byte {
	model := a.meta.RequestedModel
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return data
	}
	encoded, _ := json.Marshal(model)
	var kind string
	if json.Unmarshal(object["type"], &kind) == nil && kind != "" {
		event = kind
	}
	terminal := event == "response.completed" || event == "response.incomplete" || event == "response.failed"
	if _, ok := object["model"]; ok || terminal && object["response"] == nil {
		a.annotate(object)
		object["model"] = encoded
	}
	if rawResponse, ok := object["response"]; ok {
		var response map[string]json.RawMessage
		if json.Unmarshal(rawResponse, &response) == nil && response != nil {
			a.annotate(response)
			response["model"] = encoded
			if rewritten, err := json.Marshal(response); err == nil {
				object["response"] = rewritten
			}
		}
	}
	result, err := json.Marshal(object)
	if err != nil {
		return data
	}
	return result
}
