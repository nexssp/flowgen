package library

import "github.com/valyala/fasttemplate"

type RenderTemplateRequest struct {
	Template string `json:"template"`
	Name     string `json:"name"`
}

type RenderTemplateResponse struct {
	Text string `json:"text"`
}

// RenderTemplate demonstrates valyala/fasttemplate string substitution.
func RenderTemplate(request RenderTemplateRequest) RenderTemplateResponse {
	text := fasttemplate.ExecuteString(request.Template, "{{", "}}", map[string]interface{}{
		"name": request.Name,
	})
	return RenderTemplateResponse{Text: text}
}
