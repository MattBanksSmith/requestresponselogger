package logger

import (
	"context"
	"log/slog"
)

type labelKey struct{}

// WithLabel adds a key-value label to the context.
func WithLabel(ctx context.Context, key string, value any) context.Context {
	labels, ok := ctx.Value(labelKey{}).(map[string]slog.Attr)
	if !ok {
		labels = make(map[string]slog.Attr)
	}

	// copy to avoid mutation
	newLabels := make(map[string]slog.Attr, len(labels)+1)
	for k, v := range labels {
		newLabels[k] = v
	}

	newLabels[key] = slog.Any(key, value)

	return context.WithValue(ctx, labelKey{}, newLabels)
}

// LabelsFromContext extracts labels from context.
func LabelsFromContext(ctx context.Context) []slog.Attr {
	labels, ok := ctx.Value(labelKey{}).(map[string]slog.Attr)
	if !ok {
		return nil
	}

	result := make([]slog.Attr, 0, len(labels))
	for _, attr := range labels {
		result = append(result, attr)
	}
	return result
}
