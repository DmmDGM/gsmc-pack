package internal

import (
	"regexp"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

func Query(query string) (gsmclib.API, string, *string, *gsmclib.MonoEnvironment) {
	regexpIDTag := regexp.MustCompile(`^(?:(.+):)?(.+)@(.+)$`)
	if matches := regexpIDTag.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryTag := matches[1], matches[2], matches[3]
		return gsmclib.CoerceAPI(queryAPI), queryID, &queryTag, nil
	}

	regexpIDEnvironment := regexp.MustCompile(`^(?:(.+):)?(.+)#(.+(?:\+.+)*)$`)
	if matches := regexpIDEnvironment.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryEnvironment := matches[1], matches[2], matches[3]
		environment := QueryEnvironment(queryEnvironment)
		return gsmclib.CoerceAPI(queryAPI), queryID, nil, &environment
	}

	regexpID := regexp.MustCompile(`^(?:(.+):)?(.+)$`)
	if matches := regexpID.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID := matches[1], matches[2]
		environment := QueryEnvironment("")
		return gsmclib.CoerceAPI(queryAPI), queryID, nil, &environment
	}

	return gsmclib.UnknownAPI, "", nil, nil
}

func QueryEnvironment(queryEnvironment string) gsmclib.MonoEnvironment {
	if queryEnvironment == "" {
		return gsmclib.NewUnknownMonoEnvironment()
	}

	environment := gsmclib.NewUnknownMonoEnvironment()
	for override := range strings.SplitSeq(queryEnvironment, "+") {
		if loader := gsmclib.CoerceLoader(override); loader != gsmclib.UnknownLoader {
			environment.Loader = loader
			continue
		}

		if shader := gsmclib.CoerceShader(override); shader != gsmclib.UnknownShader {
			environment.Shader = shader
			continue
		}

		if mcversion := gsmclib.CoerceMCVersion(override); mcversion != gsmclib.UnknownMCVersion {
			environment.MCVersion = mcversion
			continue
		}
	}

	return environment
}
