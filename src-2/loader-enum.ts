/** Defines the loader enum. */
enum LoaderEnum {
    // Custompacks
    /** The default custompack loader. */
    CUSTOMPACK = "VANILLA",

    // Datapacks
    /** The default datapack loader. */
    DATAPACK = "DATAPACK",

    // Mods
    /** The Fabric mod loader. */
    FABRIC = "FABRIC",
    /** The Forge mod loader. */
    FORGE = "FORGE",
    /** The NeoForge mod loader. */
    NEOFORGE = "NEOFORGE",
    /** The Quilt mod loader. */
    QUILT = "QUILT",

    // Plugins
    /** The Bukkit plugin loader. */
    BUKKIT = "BUKKIT",
    /** The Paper plugin loader. */
    PAPER = "PAPER",
    /** The Purpur plugin loader. */
    PURPUR = "PURPUR",
    /** The Spigot plugin loader. */
    SPIGOT = "SPIGOT",

    // Resourcepacks
    /** The default resourcepack loader. */
    RESOURCEPACK = "RESOURCEPACK",

    // Shaderpacks
    /** The Iris shaderpack loader. */
    IRIS = "IRIS",
    /** The OptiFine shaderpack loader. */
    OPTIFINE = "OPTIFINE",
    /** The default shaderpack loader. */
    SHADERPACK = "SHADERPACK"
}

// Exports
export default LoaderEnum;
