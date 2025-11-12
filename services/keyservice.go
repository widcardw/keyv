package services

import (
	"fmt"
	"runtime"
	// hook "github.com/robotn/gohook"
	// "github.com/wailsapp/wails/v3/pkg/application"
)

type KeyMapping struct {
	Name string `json:"name"`
	Code int    `json:"code"`
	Mask uint16 `json:"mask"`
}

var OS = runtime.GOOS

var PlatformModifierOffset = map[string]uint16{
	"darwin":  40960,
	"windows": 0,
}

var PlatformKeyMaps = map[string]map[uint16]KeyMapping{
	"darwin": {
		40960: {"None", 0, 40960},
		40961: {"LShift", 1, 40961},
		40962: {"LCtrl", 2, 40962},
		40964: {"Lcmd/Lwin", 4, 40964},
		40968: {"Lalt/Lopt", 8, 40968},
		40976: {"RShift", 16, 40964},
		41024: {"Rcmd/Rwin", 64, 41024},
		41088: {"Ralt/Ropt", 128, 41088},
		57344: {"CapsLock", 16384, 57344},
	},
}

var ModifierMapping = map[uint16]string{
	0:     "None",
	1:     "LShift",
	2:     "LCtrl",
	4:     "Lcmd/Lwin",
	8:     "Lalt/Lopt",
	16:    "RShift",
	64:    "Rcmd/Rwin",
	128:   "Ralt/Ropt",
	16384: "CapsLock",
}

func KeyToString(k KeyMapping) []string {
	res := make([]string, 0, 16)

	if modifier_offset, ok := PlatformModifierOffset[OS]; ok {
		real_modifier := modifier_offset ^ k.Mask
		for code, km := range ModifierMapping {
			if code&real_modifier > 0 {
				res = append(res, km)
			}
		}
	} else {
		fmt.Println("OS " + OS + " not found in PlatformModifierOffset")
	}

	res = append(res, k.Name)

	return res
}

type KeyService struct{}
