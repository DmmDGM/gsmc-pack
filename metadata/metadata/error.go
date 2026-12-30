package metadata

type BadMetadataError struct{}

func (err *BadMetadataError) Error() string {
	return "bad metadata"
}
