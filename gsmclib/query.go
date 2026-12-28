package gsmclib

import (
	"regexp"
	"strings"
)

func ParseQuery(query string) (API, string, *string, *MonoEnvironment) {
	regexpIDTag := regexp.MustCompile(`^(?:(.+):)?(.+)@(.+)$`)
	if matches := regexpIDTag.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryTag := matches[1], matches[2], matches[3]
		return CoerceAPI(queryAPI), queryID, &queryTag, nil
	}

	regexpIDEnvironment := regexp.MustCompile(`^(?:(.+):)?(.+)#(.+(?:\+.+)*)$`)
	if matches := regexpIDEnvironment.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID, queryEnvironment := matches[1], matches[2], matches[3]
		environment := ParseQueryEnvironment(queryEnvironment)
		return CoerceAPI(queryAPI), queryID, nil, &environment
	}

	regexpID := regexp.MustCompile(`^(?:(.+):)?(.+)$`)
	if matches := regexpID.FindStringSubmatch(query); matches != nil {
		queryAPI, queryID := matches[1], matches[2]
		environment := ParseQueryEnvironment("")
		return CoerceAPI(queryAPI), queryID, nil, &environment
	}

	return UnknownAPI, "", nil, nil
}

func ParseQueryEnvironment(queryEnvironment string) MonoEnvironment {
	if queryEnvironment == "" {
		return NewUnknownMonoEnvironment()
	}

	environment := NewUnknownMonoEnvironment()
	for override := range strings.SplitSeq(queryEnvironment, "+") {
		if overrideLoader := CoerceLoader(override); overrideLoader != UnknownLoader {
			environment.Loader = overrideLoader
		} else if overrideShader := CoerceShader(override); overrideShader != UnknownShader {
			environment.Shader = overrideShader
		} else if overrideMCVersion := CoerceMCVersion(override); overrideMCVersion != UnknownMCVersion {
			environment.MCVersion = overrideMCVersion
		}
	}

	return environment
}
