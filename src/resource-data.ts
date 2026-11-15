// Imports
import type ResourceLoader from "./resource-loader";
import type ResourceType from "./resource-type";

export default interface ResourceData {
    filepath:   string;
    loader:     ResourceLoader;
    type:       ResourceType;
    url:        string;
    version:    string;
}
