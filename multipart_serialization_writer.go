package multipartserialization

import (
	"errors"
	"reflect"
	"strings"
	"time"
	"unicode"

	abstractions "github.com/microsoft/kiota-abstractions-go"

	"github.com/google/uuid"

	absser "github.com/microsoft/kiota-abstractions-go/serialization"
)

// MultipartSerializationWriter implements SerializationWriter for multipart/form-data.
type MultipartSerializationWriter struct {
	writer                     []byte
	onBeforeAssignFieldValues  absser.ParsableAction
	onAfterAssignFieldValues   absser.ParsableAction
	onStartObjectSerialization absser.ParsableWriter
}

// NewMultipartSerializationWriter creates a new instance of the MultipartSerializationWriter.
func NewMultipartSerializationWriter() *MultipartSerializationWriter {
	return &MultipartSerializationWriter{
		writer: make([]byte, 0),
	}
}

// WriteStringValue writes a String value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteStringValue(key string, value *string) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	if strings.ContainsAny(key, "\r\n") {
		return errors.New("header key cannot contain CRLF characters")
	}
	if strings.Contains(key, "\x00") {
		return errors.New("header key cannot contain null characters")
	}
	if strings.IndexFunc(key, func(r rune) bool {
		return unicode.IsControl(r) && r != '\t'
	}) != -1 {
		return errors.New("header key cannot contain control characters")
	}
	trimmedKey := strings.TrimSpace(key)
	if trimmedKey != "" {
		if strings.Contains(trimmedKey, ":") {
			return errors.New("header key cannot contain colon characters")
		}
		if strings.IndexFunc(trimmedKey, unicode.IsSpace) != -1 {
			return errors.New("header key cannot contain whitespace")
		}
		if strings.ContainsAny(*value, "\r\n") {
			return errors.New("header value cannot contain CRLF characters")
		}
		if strings.Contains(*value, "\x00") {
			return errors.New("header value cannot contain null characters")
		}
		if strings.IndexFunc(*value, func(r rune) bool {
			return unicode.IsControl(r) && r != '\t'
		}) != -1 {
			return errors.New("header value cannot contain control characters")
		}
		if err := w.WriteByteArrayValue("", []byte(trimmedKey)); err != nil {
			return err
		}
		if err := w.WriteByteArrayValue("", []byte(": ")); err != nil {
			return err
		}
	}
	if err := w.WriteByteArrayValue("", []byte(*value)); err != nil {
		return err
	}
	return w.WriteByteArrayValue("", []byte("\r\n"))
}

// WriteBoolValue writes a Bool value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteBoolValue(key string, value *bool) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of bool value is not supported with MultipartSerializationWriter")
}

// WriteByteValue writes a Byte value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteByteValue(key string, value *byte) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of byte value is not supported with MultipartSerializationWriter")
}

// WriteInt8Value writes a int8 value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteInt8Value(key string, value *int8) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of int8 value is not supported with MultipartSerializationWriter")
}

// WriteInt32Value writes a Int32 value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteInt32Value(key string, value *int32) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of int32 value is not supported with MultipartSerializationWriter")
}

// WriteInt64Value writes a Int64 value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteInt64Value(key string, value *int64) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of int64 value is not supported with MultipartSerializationWriter")
}

// WriteFloat32Value writes a Float32 value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteFloat32Value(key string, value *float32) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of float32 value is not supported with MultipartSerializationWriter")
}

// WriteFloat64Value writes a Float64 value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteFloat64Value(key string, value *float64) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of float64 value is not supported with MultipartSerializationWriter")
}

// WriteTimeValue writes a Time value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteTimeValue(key string, value *time.Time) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of time value is not supported with MultipartSerializationWriter")
}

// WriteISODurationValue writes a ISODuration value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteISODurationValue(key string, value *absser.ISODuration) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of ISODuration value is not supported with MultipartSerializationWriter")
}

// WriteTimeOnlyValue writes a TimeOnly value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteTimeOnlyValue(key string, value *absser.TimeOnly) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of TimeOnly value is not supported with MultipartSerializationWriter")
}

// WriteDateOnlyValue writes a DateOnly value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteDateOnlyValue(key string, value *absser.DateOnly) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of DateOnly value is not supported with MultipartSerializationWriter")
}

// WriteUUIDValue writes a UUID value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteUUIDValue(key string, value *uuid.UUID) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of UUID value is not supported with MultipartSerializationWriter")
}

// WriteByteArrayValue writes a ByteArray value to underlying the byte array.
func (w *MultipartSerializationWriter) WriteByteArrayValue(key string, value []byte) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value != nil {
		w.writer = append(w.writer, value...)
	}
	return nil
}

// WriteObjectValue writes a Parsable value to underlying the byte array.
func isNil(i any) bool {
	if i == nil {
		return true
	}
	val := reflect.ValueOf(i)
	switch val.Kind() {
	case reflect.Ptr, reflect.Map, reflect.Func, reflect.Chan, reflect.Slice, reflect.Interface, reflect.UnsafePointer:
		return val.IsNil()
	}
	return false
}

func (w *MultipartSerializationWriter) WriteObjectValue(key string, item absser.Parsable, additionalValuesToMerge ...absser.Parsable) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	for _, additionalValue := range additionalValuesToMerge {
		if !isNil(additionalValue) {
			return errors.New("merging additional values is not supported with MultipartSerializationWriter")
		}
	}
	if item != nil && !isNil(item) {
		body, ok := item.(abstractions.MultipartBody)
		if !ok {
			return errors.New("only the serialization of multipart bodies is supported with MultipartSerializationWriter")
		}
		if body.GetBoundary() == "" {
			return errors.New("multipart body boundary cannot be empty")
		}
		abstractions.InvokeParsableAction(w.GetOnBeforeSerialization(), item)
		err := abstractions.InvokeParsableWriter(w.GetOnStartObjectSerialization(), item, w)
		if err != nil {
			return err
		}
		err = item.Serialize(w)
		if err != nil {
			return err
		}
		abstractions.InvokeParsableAction(w.GetOnAfterObjectSerialization(), item)
	}
	return nil
}

// WriteCollectionOfObjectValues writes a collection of Parsable values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfObjectValues(key string, collection []absser.Parsable) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfStringValues writes a collection of String values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfStringValues(key string, collection []string) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfInt32Values writes a collection of Int32 values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfInt32Values(key string, collection []int32) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfInt64Values writes a collection of Int64 values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfInt64Values(key string, collection []int64) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfFloat32Values writes a collection of Float32 values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfFloat32Values(key string, collection []float32) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfFloat64Values writes a collection of Float64 values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfFloat64Values(key string, collection []float64) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfTimeValues writes a collection of Time values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfTimeValues(key string, collection []time.Time) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfISODurationValues writes a collection of ISODuration values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfISODurationValues(key string, collection []absser.ISODuration) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfTimeOnlyValues writes a collection of TimeOnly values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfTimeOnlyValues(key string, collection []absser.TimeOnly) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfDateOnlyValues writes a collection of DateOnly values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfDateOnlyValues(key string, collection []absser.DateOnly) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfUUIDValues writes a collection of UUID values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfUUIDValues(key string, collection []uuid.UUID) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfBoolValues writes a collection of Bool values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfBoolValues(key string, collection []bool) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfByteValues writes a collection of Byte values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfByteValues(key string, collection []byte) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// WriteCollectionOfInt8Values writes a collection of int8 values to underlying the byte array.
func (w *MultipartSerializationWriter) WriteCollectionOfInt8Values(key string, collection []int8) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(collection) == 0 {
		return nil
	}
	return errors.New("collections serialization is not supported with MultipartSerializationWriter")
}

// GetSerializedContent returns the resulting byte array from the serialization writer.
func (w *MultipartSerializationWriter) GetSerializedContent() ([]byte, error) {
	if w == nil {
		return nil, errors.New("writer cannot be nil")
	}
	if w.writer == nil {
		return make([]byte, 0), nil
	}
	result := make([]byte, len(w.writer))
	copy(result, w.writer)
	return result, nil
}

// WriteAnyValue an unknown value as a parameter.
func (w *MultipartSerializationWriter) WriteAnyValue(key string, value interface{}) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if value == nil {
		return nil
	}
	return errors.New("serialization of any value is not supported with MultipartSerializationWriter")
}

// WriteAdditionalData writes additional data to underlying the byte array.
func (w *MultipartSerializationWriter) WriteAdditionalData(value map[string]interface{}) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	if len(value) == 0 {
		return nil
	}
	return errors.New("serialization of additional data is not supported with MultipartSerializationWriter")
}

// Close clears the internal buffer.
func (w *MultipartSerializationWriter) Close() error {
	if w == nil {
		return nil
	}
	w.writer = make([]byte, 0)
	return nil
}

func (w *MultipartSerializationWriter) WriteNullValue(key string) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	return nil
}

func (w *MultipartSerializationWriter) GetOnBeforeSerialization() absser.ParsableAction {
	if w == nil {
		return nil
	}
	return w.onBeforeAssignFieldValues
}

func (w *MultipartSerializationWriter) SetOnBeforeSerialization(action absser.ParsableAction) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	w.onBeforeAssignFieldValues = action
	return nil
}

func (w *MultipartSerializationWriter) GetOnAfterObjectSerialization() absser.ParsableAction {
	if w == nil {
		return nil
	}
	return w.onAfterAssignFieldValues
}

func (w *MultipartSerializationWriter) SetOnAfterObjectSerialization(action absser.ParsableAction) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	w.onAfterAssignFieldValues = action
	return nil
}

func (w *MultipartSerializationWriter) GetOnStartObjectSerialization() absser.ParsableWriter {
	if w == nil {
		return nil
	}
	return w.onStartObjectSerialization
}

func (w *MultipartSerializationWriter) SetOnStartObjectSerialization(writer absser.ParsableWriter) error {
	if w == nil {
		return errors.New("writer cannot be nil")
	}
	w.onStartObjectSerialization = writer
	return nil
}
