package api

import (
	"errors"

	"github.com/basebytes/tools"
)

func newRenderSearchFunc(t Transport) Render {
	return func(templateId string, o ...func(*RenderRequest)) (*Response, error) {
		var r = RenderRequest{body: make(map[string]interface{})}
		for _, f := range o {
			f(&r)
		}
		if templateId != "" {
			r.body["id"] = templateId
		} else if _, ok := r.body["source"]; !ok {
			return nil, errors.New("missing required param templateId or source")
		}
		body := tools.EncodeBytes(r.body)
		r.Body = &body
		r.uris = r.getUris
		r.method = r.getMethod
		return r.Do(r.ctx, t)
	}
}

type Render func(templateId string, o ...func(*RenderRequest)) (*Response, error)

func (f Render) WithParam(params map[string]interface{}) func(*RenderRequest) {
	return func(r *RenderRequest) {
		if params != nil {
			r.body["params"] = params
		}
	}
}

func (f Render) WithSource(source map[string]interface{}) func(*RenderRequest) {
	return func(r *RenderRequest) {
		if source != nil {
			r.body["source"] = source
		}
	}
}

type RenderRequest struct {
	BaseRequest
	body map[string]interface{}
}

func (r *RenderRequest) getUris() (uris []string) {
	if len(r.Index) > 0 {
		uris = append(uris, r.Index)
	}
	uris = append(uris, "_render", "template")
	return
}

func (r *RenderRequest) getMethod() string {
	return MethodPostFunc()
}
