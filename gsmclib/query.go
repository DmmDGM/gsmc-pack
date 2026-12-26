package gsmclib

import (
	"regexp"
	"strings"
)

func ParseQueryAPI(queryAPI string) API {
	if queryAPI == "" {
		return AnyAPI
	}

	return MapStringToAPI(queryAPI)
}

func ParseQueryEnvironment(queryEnvironment string) *MonoEnvironment {
	environment := InitUnknownMonoEnvironment()

	if queryEnvironment == "" {
		return &environment
	}

	for filter := range strings.SplitSeq(queryEnvironment, "+") {
		if loader := MapStringToLoader(filter); loader != UnknownLoader {
			environment.Loader = loader
		} else if shader := MapStringToShader(filter); shader != UnknownShader {
			environment.Shader = shader
		} else if version := MapStringToVersion(filter); version != UnknownMinecraftVersion {
			environment.Version = filter
		}
	}

	return &environment
}

func ParseQuery(query string) (API, string, *string, *MonoEnvironment) {
	regexpIDTag := regexp.MustCompile(`^(?:(.+):)?(.+)@(.+)$`)
	if matches := regexpIDTag.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryTag := matches[1], matches[2], matches[3]
		return ParseQueryAPI(queryAPI), queryID, &queryTag, nil
	}

	regexpIDEnvironment := regexp.MustCompile(`^(?:(.+):)?(.+)#(.+(?:\+.+)*)$`)
	if matches := regexpIDEnvironment.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryEnvironment := matches[1], matches[2], matches[3]
		return ParseQueryAPI(queryAPI), queryID, nil, ParseQueryEnvironment(queryEnvironment)
	}

	regexpID := regexp.MustCompile(`^(?:(.+):)?(.+)$`)
	if matches := regexpID.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID := matches[1], matches[2]
		return ParseQueryAPI(queryAPI), queryID, nil, ParseQueryEnvironment("")
	}

	return UnknownAPI, "", nil, nil
}
