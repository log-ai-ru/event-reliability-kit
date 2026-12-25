package evidence

import "errors"

type AppendCommand struct {
	context EnvelopeContext
	payload EventPayload
}

func NewAppendCommand(
	context EnvelopeContext,
	payload EventPayload,
) (AppendCommand, error) {
	if payload == nil {
		return AppendCommand{}, errors.New("evidence payload is required")
	}
	if payload.eventType() == "" {
		return AppendCommand{}, errors.New("unsupported evidence payload")
	}

	return AppendCommand{
		context: cloneEnvelopeContext(context),
		payload: payload,
	}, nil
}

func (c AppendCommand) Context() EnvelopeContext {
	return cloneEnvelopeContext(c.context)
}

func (c AppendCommand) Payload() EventPayload {
	return c.payload
}
