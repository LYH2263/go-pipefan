package pipefan

import (
	"example.com/pipefan/internal/record"
)

func toInternalRecord(rec Record) record.Record {
	return record.Record{
		ID:        rec.ID,
		Topic:     rec.Topic,
		Payload:   rec.Payload,
		Headers:   rec.Headers,
		CreatedAt: rec.CreatedAt,
	}
}

func fromInternalRecord(rec record.Record) Record {
	return Record{
		ID:        rec.ID,
		Topic:     rec.Topic,
		Payload:   record.ClonePayload(rec.Payload),
		Headers:   record.CloneStringMap(rec.Headers),
		CreatedAt: rec.CreatedAt,
	}
}
