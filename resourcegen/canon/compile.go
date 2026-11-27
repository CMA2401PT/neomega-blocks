package canon

import (
	"encoding/json"
	"neomega-blocks/resourcegen"
	"path/filepath"
)

// Compile 将一侧的 PyMCTranslate 默认属性转为 CanonBlock 使用的 IR 属性表。
func Compile(d resourcegen.Directories, source, destination string) {
	defaults := ReadDefaults(filepath.Join(d.Work, source))
	d.Write(destination, resourcegen.Must(json.Marshal(defaults)))
}
