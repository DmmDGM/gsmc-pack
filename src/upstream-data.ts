// Imports
import type RegistryIdentifier from "./registry-identifier";
import type ResourceLoader from "./resource-loader";
import type ResourceType from "./resource-type";

export default interface UpstreamData {
    readonly hash:      string;
    readonly id:        string;
    readonly loaders:   readonly ResourceLoader[];
    readonly registry:  RegistryIdentifier;
    readonly tag:       string;
    readonly types:     readonly ResourceType[];
    readonly url:       string;
    readonly versions:  readonly string[];
}
