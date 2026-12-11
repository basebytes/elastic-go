package entity

type RenderResult struct {
	Error    *ErrorDetail `json:"error,omitempty"`
	Status   int32       `json:"status,omitempty"`
	Template struct {
		Query map[string]interface{} `json:"query,omitempty" mapstructure:"query"`
	} `json:"template_output,omitempty" mapstructure:"template_output"`
}
