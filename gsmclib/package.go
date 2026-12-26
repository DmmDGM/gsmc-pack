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

func InitUnknownPackage() Package {
	return Package{
		Environment: InitUnknownPolyEnvironment(),
		Types:       []Type{UnknownType},
		Upstream:    InitUnknownUpstream(),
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
