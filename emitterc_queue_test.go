package yaml

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
)

// TestEmitEventQueueStaysShort verifies that the emitter's event queue holds
// only the events it is waiting on, not every event of the stream. The stream
// has many documents, long sequences, empty collections, and deeply nested
// mappings and sequences, in which the queue is never empty between events.
func TestEmitEventQueueStaysShort(t *testing.T) {
	var emitter yaml_emitter_t
	yaml_emitter_initialize(&emitter)
	var output []byte
	yaml_emitter_set_output_string(&emitter, &output)

	var event yaml_event_t
	emit := func() {
		t.Helper()
		if !yaml_emitter_emit(&emitter, &event) {
			t.Fatalf("emit failed: %s", emitter.problem)
		}
		if cap(emitter.events) > initial_queue_size {
			t.Fatalf("event queue grew to capacity %d", cap(emitter.events))
		}
	}
	scalar := func(value string) {
		yaml_scalar_event_initialize(&event, nil, nil, []byte(value), true, false, yaml_PLAIN_SCALAR_STYLE)
		emit()
	}
	startMapping := func() {
		yaml_mapping_start_event_initialize(&event, nil, nil, true, yaml_BLOCK_MAPPING_STYLE)
		emit()
	}
	endMapping := func() {
		yaml_mapping_end_event_initialize(&event)
		emit()
	}
	startSequence := func() {
		yaml_sequence_start_event_initialize(&event, nil, nil, true, yaml_BLOCK_SEQUENCE_STYLE)
		emit()
	}
	endSequence := func() {
		yaml_sequence_end_event_initialize(&event)
		emit()
	}
	startDocument := func(implicit bool) {
		yaml_document_start_event_initialize(&event, nil, nil, implicit)
		emit()
	}
	endDocument := func() {
		yaml_document_end_event_initialize(&event, true)
		emit()
	}

	var want []interface{}
	yaml_stream_start_event_initialize(&event, yaml_UTF8_ENCODING)
	emit()
	for document := 0; document < 100; document++ {
		startDocument(document == 0)
		startMapping()
		scalar("items")
		startSequence()
		var items []interface{}
		for item := 0; item < 100; item++ {
			scalar(fmt.Sprintf("item-%d", item))
			items = append(items, fmt.Sprintf("item-%d", item))
		}
		endSequence()
		endMapping()
		endDocument()
		want = append(want, map[string]interface{}{"items": items})
	}

	const depth = 1000
	startDocument(false)
	var nested interface{} = "b"
	for level := 0; level < depth; level++ {
		startMapping()
		scalar("a")
	}
	scalar("b")
	for level := 0; level < depth; level++ {
		endMapping()
	}
	endDocument()
	nested = "b"
	for level := 0; level < depth; level++ {
		nested = map[string]interface{}{"a": nested}
	}
	want = append(want, nested)

	startDocument(false)
	for level := 0; level < depth; level++ {
		startSequence()
	}
	scalar("x")
	for level := 0; level < depth; level++ {
		endSequence()
	}
	endDocument()
	nested = "x"
	for level := 0; level < depth; level++ {
		nested = []interface{}{nested}
	}
	want = append(want, nested)

	startDocument(false)
	startMapping()
	empties := map[string]interface{}{}
	for item := 0; item < 100; item++ {
		scalar(fmt.Sprintf("m%d", item))
		startMapping()
		endMapping()
		scalar(fmt.Sprintf("s%d", item))
		startSequence()
		endSequence()
		empties[fmt.Sprintf("m%d", item)] = map[string]interface{}{}
		empties[fmt.Sprintf("s%d", item)] = []interface{}{}
	}
	endMapping()
	endDocument()
	want = append(want, empties)

	yaml_stream_end_event_initialize(&event)
	emit()

	var got []interface{}
	dec := NewDecoder(bytes.NewReader(output))
	for {
		var v interface{}
		if err := dec.Decode(&v); err != nil {
			break
		}
		got = append(got, v)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoding the output gave %d documents, which differ from the %d emitted", len(got), len(want))
	}
}
