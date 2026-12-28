package requestsio

import (
	"bytes"
	"context"

	"github.com/apache/beam/sdks/v2/go/pkg/beam"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/log"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/register"
	"github.com/gophertools/requests/v2"
)

func init() {
	register.DoFn2x1[context.Context, any, []byte](&RequestsIO{})
}

type PubsubResultError struct {
	MessageID    string
	ErrorMessage string
}

func Post(s beam.Scope, url string, targetData beam.PCollection) beam.PCollection {
	s = s.Scope("arqbeam.requestsIO.Post")

	return beam.ParDo(s, &RequestsIO{
		URL: url,
	}, targetData)
}

type RequestsIO struct {
	URL string
}

func (fn *RequestsIO) ProcessElement(ctx context.Context, value any) []byte {
	var stationResp bytes.Buffer
	// BodyJSON uses encoding/json/v2 since requests v2, which changes the payload
	// (e.g. nil slices become [] instead of null). Keep the v1 encoding.
	err := requests.
		URL(fn.URL).
		BodySerializer(requests.JSONV1Serializer, value).
		ContentType("application/json").
		ToWriter(&stationResp).
		Fetch(ctx)

	if err != nil {
		log.Errorf(ctx, "RequestIO process element failed: %v", err)
	}

	return stationResp.Bytes()
}
