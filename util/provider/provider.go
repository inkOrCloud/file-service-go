package provider

type Provider[T any] interface {
	Provide() T
	Swap(T) error
}
