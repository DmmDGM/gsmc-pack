package gsmclib

type Registry interface {
	File(srcpath string, retries int) (string, Package, error)
	IDEnvironment(id string, environment MonoEnvironment, retries int) ([]string, map[string]Package, error)
	IDTag(id string, tag string, retries int) (string, Package, error)
	SlugEnvironment(slug string, environment MonoEnvironment, retries int) ([]string, map[string]Package, error)
	SlugTag(slug string, tag string, retries int) (string, Package, error)
}
