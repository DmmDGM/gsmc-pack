import ArchiveFile from "./archive-file";
import GSMCPackFile from "./gsmcpack-file";
import ResourceEntry from "./resource-entry";

const gsmcp = new GSMCPackFile("/home/dmmdgm/test2/gsmc-pack.json");
const { resources } = await gsmcp.read();
const rsrcData = resources["test"]
const rsrc = new ResourceEntry(rsrcData);