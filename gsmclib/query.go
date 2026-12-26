package gsmclib

import (
	"regexp"
	"strings"
)

func ParseQuery(query string) (API, string, *string, *MonoEnvironment) {
	regexpIDTag := regexp.MustCompile(`^(?:(.+):)?(.+)@(.+)$`)
	if matches := regexpIDTag.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryTag := matches[1], matches[2], matches[3]
		return ParseQueryAPI(queryAPI), queryID, &queryTag, nil
	}

	regexpIDEnvironment := regexp.MustCompile(`^(?:(.+):)?(.+)#(.+(?:\+.+)*)$`)
	if matches := regexpIDEnvironment.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryEnvironment := matches[1], matches[2], matches[3]
		environment := ParseQueryEnvironment(queryEnvironment)
		return ParseQueryAPI(queryAPI), queryID, nil, &environment
	}

	regexpID := regexp.MustCompile(`^(?:(.+):)?(.+)$`)
	if matches := regexpID.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID := matches[1], matches[2]
		environment := ParseQueryEnvironment("")
		return ParseQueryAPI(queryAPI), queryID, nil, &environment
	}

	return UnknownAPI, "", nil, nil
}

func ParseQueryAPI(queryAPI string) API {
	if queryAPI == "" {
		return AnyAPI
	}

	return MapStringToAPI(queryAPI)
}

func ParseQueryEnvironment(queryEnvironment string) MonoEnvironment {
	environment := InitUnknownMonoEnvironment()

	if queryEnvironment == "" {
		return environment
	}

	for filter := range strings.SplitSeq(queryEnvironment, "+") {
		if loader := MapStringToLoader(filter); loader != UnknownLoader {
			environment.Loader = loader
		} else if shader := MapStringToShader(filter); shader != UnknownShader {
			environment.Shader = shader
		} else if version := MapStringToMCVersion(filter); version != UnknownMCVersion {
			environment.MCVersion = version
		}
	}

	return environment
}
