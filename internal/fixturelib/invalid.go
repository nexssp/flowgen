package fixturelib

type PointerRequest struct {
	Value *string
}

func BadZero() Response                                  { return Response{} }
func BadMultiple(request Request, extra string) Response { return Response{Name: request.ID + extra} }
func BadRequestPointer(request *Request) Request         { return *request }
func BadResponsePointer(request Request) *Response       { return &Response{Name: request.ID} }
func BadVariadic(request Request, _ ...string) Response  { return Response{Name: request.ID} }
func BadGeneric[Value any](request Request) Response {
	var zero Response
	_ = request
	var _ Value
	return zero
}

func BadResult(request Request) (response Response, count int) { return Response{Name: request.ID}, 0 }
func BadPayload(_ PointerRequest) Response                     { return Response{} }
