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

func (pkg Package) Initialize() Package {
	pkgtypeSelector := func(pkgtype Type) bool { return CoerceType(pkgtype) != UnknownType }
	pkg.Environment = pkg.Environment.Initialize()
	pkg.Types = xslices.Ensure(xslices.SelectFunc(pkg.Types, pkgtypeSelector), AnyType)
	pkg.Upstream = pkg.Upstream.Initialize()
	return pkg
}
