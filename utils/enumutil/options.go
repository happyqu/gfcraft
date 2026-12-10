package enumutil

import "slices"

type Option struct {
	Value any    `json:"value"`
	Label string `json:"label"`
}

type EnumItem[T comparable] struct {
	Value T
	Label string
}

type Enum[T comparable] struct {
	items []EnumItem[T]
}

func New[T comparable](items ...EnumItem[T]) Enum[T] {
	return Enum[T]{items: slices.Clone(items)}
}

func Item[T comparable](value T, label string) EnumItem[T] {
	return EnumItem[T]{Value: value, Label: label}
}

func (e Enum[T]) Labels() map[T]string {
	labels := make(map[T]string, len(e.items))
	for _, item := range e.items {
		labels[item.Value] = item.Label
	}
	return labels
}

func (e Enum[T]) Options() []Option {
	options := make([]Option, 0, len(e.items))
	for _, item := range e.items {
		options = append(options, Option{Value: item.Value, Label: item.Label})
	}
	return options
}
