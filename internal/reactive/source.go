package reactive

// SourceSeal is embedded by framework reactive types (including root ggui types)
// so that external packages cannot implement Source[T] directly except through
// ggui.NewLift.
type SourceSeal struct{}

func (SourceSeal) sealedSource() {}

// Source is a sealed read-only reactive source.
type Source[T any] interface {
	Readable[T]
	AnyReader
	sealedSource()
}
