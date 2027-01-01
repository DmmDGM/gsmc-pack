package auxiliary

import (
	"regexp"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

func Query(query string) (gsmclib.API, string, *string, *gsmclib.MonoEnvironment) {
	regexpIDTag := regexp.MustCompile(`^(?:(.+):)?(.+)@(.+)$`)
	if matches := regexpIDTag.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryTag := matches[1], matches[2], matches[3]
		return gsmclib.API(queryAPI), queryID, &queryTag, nil
	}

	regexpIDEnvironment := regexp.MustCompile(`^(?:(.+):)?(.+)#(.+(?:\+.+)*)$`)
	if matches := regexpIDEnvironment.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryEnvironment := matches[1], matches[2], matches[3]
		environment := QueryEnvironment(queryEnvironment)
		return gsmclib.API(queryAPI), queryID, nil, &environment
	}

	regexpID := regexp.MustCompile(`^(?:(.+):)?(.+)$`)
	if matches := regexpID.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID := matches[1], matches[2]
		environment := QueryEnvironment("")
		return gsmclib.API(queryAPI), queryID, nil, &environment
	}

	return gsmclib.UnknownAPI, "", nil, nil
}

func QueryEnvironment(queryEnvironment string) gsmclib.MonoEnvironment {
	if queryEnvironment == "" {
		return gsmclib.MonoEnvironment{}
	}

	var environment gsmclib.MonoEnvironment
	for override := range strings.SplitSeq(queryEnvironment, "+") {
		if loader := gsmclib.Loader(strings.ToUpper(override)); gsmclib.LoaderType(loader) != gsmclib.UnknownType {
			environment.Loader = loader
		} else if shader := gsmclib.Shader(strings.ToUpper(override)); gsmclib.ShaderType(shader) != gsmclib.UnknownType {
			environment.Shader = shader
		} else if override != "" {
			environment.MCVersion = gsmclib.MCVersion(override)
		}
	}

	return environment
}
