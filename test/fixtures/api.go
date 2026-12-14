package fixtures

import (
	"bytes"
	"encoding/json"

	"github.com/jasonsites/go-starter-kit/internal/http/jsonapi"
	"github.com/jasonsites/go-starter-kit/internal/modules/example"
)

func ComposeJSONBody(body jsonapi.RequestBody) *bytes.Buffer {
	b, _ := json.Marshal(body)
	return bytes.NewBuffer([]byte(b))
}

func ExampleRequest(model *example.ExampleDTORequest) jsonapi.RequestBody {
	return jsonapi.RequestBody{
		Data: &jsonapi.RequestResource{
			Type:       "example",
			Attributes: model,
		}}
}
