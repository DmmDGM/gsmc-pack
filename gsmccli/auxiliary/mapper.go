package auxiliary

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

var DirpathMapper = map[gsmclib.Type]string{
	gsmclib.DatapackType:     gsmclib.InstanceDatapacksDirpath,
	gsmclib.ModType:          gsmclib.InstanceModsDirpath,
	gsmclib.PluginType:       gsmclib.InstancePluginsDirpath,
	gsmclib.ResourcepackType: gsmclib.InstanceResourcepacksDirpath,
	gsmclib.ShaderpackType:   gsmclib.InstanceShaderpacksDirpath,
}
