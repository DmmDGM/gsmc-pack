package gsmclib

import (
	"regexp"
	"strings"
)

func MapQueryAPI(queryAPI string) *API {
	switch strings.ToUpper(queryAPI) {
	case string(ModrinthAPI):
		api := ModrinthAPI
		return &api
	}

	return nil
}

func MapQueryEnvironment(queryEnvironment string) *MonoEnvironment {
	environment := NewUnknownEnvironment()

	for filter := range strings.SplitSeq(queryEnvironment, "+") {
		switch strings.ToUpper(filter) {
		case string(DatapackLoader):
			environment.Loader = DatapackLoader

		case string(FabricLoader):
			environment.Loader = FabricLoader
		case string(ForgeLoader):
			environment.Loader = ForgeLoader
		case string(NeoForgeLoader):
			environment.Loader = NeoForgeLoader
		case string(QuiltLoader):
			environment.Loader = QuiltLoader

		case string(BukkitLoader):
			environment.Loader = BukkitLoader
		case string(PaperLoader):
			environment.Loader = PaperLoader
		case string(PurpurLoader):
			environment.Loader = PurpurLoader
		case string(SpigotLoader):
			environment.Loader = SpigotLoader

		case string(NoLoader):
			environment.Loader = NoLoader

		case string(IrisShader):
			environment.Shader = IrisShader
		case string(OptifineShader):
			environment.Shader = OptifineShader

		case string(NoShader):
			environment.Shader = NoShader

		default:
			environment.Version = filter
		}
	}

	return &environment
}

func ParseQuery(query string) (*API, string, *string, *MonoEnvironment) {
	regexpIDTag := regexp.MustCompile(`^(?:(.+):)?(.+)@(.+)$`)
	if matches := regexpIDTag.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryTag := matches[1], matches[2], matches[3]
		return MapQueryAPI(queryAPI), queryID, &queryTag, nil
	}

	regexpIDEnvironment := regexp.MustCompile(`^(?:(.+):)?(.+)#(.+(?:\+.+)*)$`)
	if matches := regexpIDEnvironment.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryEnvironment := matches[1], matches[2], matches[3]
		return MapQueryAPI(queryAPI), queryID, nil, MapQueryEnvironment(queryEnvironment)
	}

	regexpID := regexp.MustCompile(`^(?:(.+):)?(.+)$`)
	if matches := regexpID.FindStringSubmatch(query); matches != nil {
		environment := NewUnknownEnvironment()
		queryAPI, queryID := matches[1], matches[2]
		return MapQueryAPI(queryAPI), queryID, nil, &environment
	}

	return nil, "", nil, nil
}
