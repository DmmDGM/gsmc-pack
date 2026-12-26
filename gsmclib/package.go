package gsmclib

type Package struct {
	Environment PolyEnvironment `json:"environment"`
	Types       []Type          `json:"types"`
	Upstream    Upstream        `json:"upstream"`
}

func InitPackage() Package {
	return Package{
		Environment: InitPolyEnvironment(),
		Types:       []Type{AnyType},
		Upstream:    InitUpstream(),
	}
}

func NewUnknownPackage() Package {
	return Package{
		Environment: NewUnknownPolyEnvironment(),
		Types:       []Type{UnknownType},
		Upstream:    NewUnknownUpstream(),
	}
}

func ReinitPackage(pkg Package) Package {
	pkg.Environment = ReinitPolyEnvironment(pkg.Environment)

	var types []Type
	for _, pkgtype := range pkg.Types {
		if MapStringToType(string(pkgtype)) != UnknownType {
			types = append(types, pkgtype)
		}
	}
	if len(types) > 0 {
		pkg.Types = types
	} else {
		pkg.Types = []Type{AnyType}
	}

	pkg.Upstream = ReinitUpstream(pkg.Upstream)

	return pkg
}
