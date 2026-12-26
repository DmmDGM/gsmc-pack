package gsmclib

type Registry interface {
	FetchPackageFromBinary(data []byte, retries int) (string, Package, error)
	FetchPackageFromFile(srcpath string, retries int) (string, Package, error)
	FetchPackageFromIDTag(id string, tag string, retries int) (string, Package, error)
	FetchPackageFromSlugTag(slug string, tag string, retries int) (string, Package, error)
	FetchPackagesFromIDEnvironment(id string, environment MonoEnvironment, retries int) ([]string, map[string]Package, error)
	FetchPackagesFromSlugEnvironment(slug string, environment MonoEnvironment, retries int) ([]string, map[string]Package, error)
	TestRegistry(retries int) error
}
