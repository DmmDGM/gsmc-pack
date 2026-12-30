package gsmclib

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"os"

	"github.com/dmmdgm/gsmc-pack/utility/xslices"
)

type Package struct {
	Environment PolyEnvironment `json:"environment"`
	Types       []Type          `json:"types"`
	Upstream    Upstream        `json:"upstream"`
}

func HashPackage(srcpath string) (string, error) {
	file, err := os.Open(srcpath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha1.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), err
}

func NewPackage() Package {
	return Package{
		Environment: NewPolyEnvironment(),
		Types:       []Type{AnyType},
		Upstream:    NewUpstream(),
	}
}

func NewUnknownPackage() Package {
	return Package{
		Environment: NewUnknownPolyEnvironment(),
		Types:       []Type{UnknownType},
		Upstream:    NewUnknownUpstream(),
	}
}

func (pkg Package) WithoutUnknown() Package {
	pkg = pkg.WithoutUnknownEnvironment()
	pkg = pkg.WithoutUnknownTypes()
	pkg = pkg.WithoutUnknownUpstream()
	return pkg
}

func (pkg Package) WithoutUnknownEnvironment() Package {
	pkg.Environment = pkg.Environment.WithoutUnknown()
	return pkg
}

func (pkg Package) WithoutUnknownTypes() Package {
	selector := func(pkgtype Type) bool { return CoerceType(pkgtype) != UnknownType }
	pkg.Types = xslices.Ensure(xslices.SelectFunc(pkg.Types, selector), AnyType)
	return pkg
}

func (pkg Package) WithoutUnknownUpstream() Package {
	pkg.Upstream = pkg.Upstream.WithoutUnknown()
	return pkg
}
