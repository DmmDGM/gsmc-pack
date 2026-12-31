package gsmclib

type Registry interface {
	File(string, int) (string, Package, error)
	IDEnvironment(string, MonoEnvironment, int) ([]string, map[string]Package, error)
	IDTag(string, string, int) (string, Package, error)
	SlugEnvironment(string, MonoEnvironment, int) ([]string, map[string]Package, error)
	SlugTag(string, string, int) (string, Package, error)
}
