package gsmclib

import (
	"regexp"
	"strings"
)

func ParseQuery(query string) (API, string, *string, *MonoEnvironment) {
	regexpIDTag := regexp.MustCompile(`^(?:(.+):)?(.+)@(.+)$`)
	if matches := regexpIDTag.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryTag := matches[1], matches[2], matches[3]
		return MapStringToAPI(queryAPI), queryID, &queryTag, nil
	}

	regexpIDEnvironment := regexp.MustCompile(`^(?:(.+):)?(.+)#(.+(?:\+.+)*)$`)
	if matches := regexpIDEnvironment.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryEnvironment := matches[1], matches[2], matches[3]
		environment := ParseQueryEnvironment(queryEnvironment)
		return MapStringToAPI(queryAPI), queryID, nil, &environment
	}

	regexpID := regexp.MustCompile(`^(?:(.+):)?(.+)$`)
	if matches := regexpID.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID := matches[1], matches[2]
		environment := ParseQueryEnvironment("")
		return MapStringToAPI(queryAPI), queryID, nil, &environment
	}

	return UnknownAPI, "", nil, nil
}

func ParseQueryEnvironment(queryEnvironment string) MonoEnvironment {
	environment := NewUnknownMonoEnvironment()

	if queryEnvironment == "" {
		return environment
	}

	for override := range strings.SplitSeq(queryEnvironment, "+") {
		environment.Loader = environment.Loader.Otherwise(MapStringToLoader(override))
		environment.MCVersion = environment.MCVersion.Otherwise(MapStringToMCVersion(override))
		environment.Shader = environment.Shader.Otherwise(MapStringToShader(override))
	}

	return environment
}
