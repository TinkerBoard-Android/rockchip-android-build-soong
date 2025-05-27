//           Copyright 2024 Rockchip Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// To support appendTo property

package android

import (
    "fmt"
    "strings"
)

func init() {
    InitRegistrationContext.PreDepsMutators(func(ctx RegisterMutatorsContext) {
        ctx.BottomUp("append_plugin", fileGroupPluginDeps).
		Parallel().
		UsesReverseDependencies()
    })
}

// androidPluginProvider is only for SourceFileProducer.
type androidPluginProvider interface {
    SourceFileProducer
    IsAppendTo(string, string) bool
}

//PluginWithTag decodes AppendTo in the format "name{.tag}" into the module name and tag
func PluginWithTag(s string) (module, tag string) {
    if len(s) > 1 {
        module = s;
        if tagStart := strings.IndexByte(s, '{'); tagStart > 0 {
            if module[len(module)-1] == '}' {
                tag = module[tagStart+1 : len(module)-1]
                module = module[:tagStart]
            }
        }
        if tag == "" {
            tag = "srcs"
        }
    }
    return module, tag
}

func (fg *fileGroup) IsAppendTo(name, tag string) bool {
    for _, plugin := range fg.properties.AppendTo {
        m, t := PluginWithTag(plugin)
        // format: name{tag}, tag represents property of plugin.
        if m==name && t==tag {
            return true
        }
    }
    return false
}


func isAppendTo(name, tag string) func(Module) bool {
    return func(module Module) bool {
        if plugin, ok := module.(androidPluginProvider); ok {
            return plugin.IsAppendTo(name, tag)
        }
        return false
    }
}

func getPathsFromModuleDepWithSourceFileProducer(ctx ModuleWithDepsPathContext, path, moduleName, tag string) (Paths, error) {
    module := GetModuleFromPathDep(ctx, moduleName, tag)
    if module == nil {
        return nil, missingDependencyError{[]string{moduleName}}
    }
    if aModule, ok := module.(Module); ok && !aModule.Enabled(ctx) {
        return nil, missingDependencyError{[]string{moduleName}}
    }
    if srcProducer, ok := module.(SourceFileProducer); ok {
        return srcProducer.Srcs(), nil
    } else {
        return nil, fmt.Errorf("path dependency %q is not a source file producing module", path)
    }
}

func PathForPluginModuleSrc(ctx ModuleContext, tag string) Paths {
    var expandedSrcFiles Paths
    ctx.VisitDirectDeps(func(dep Module) {
        if isAppendTo(ctx.Module().base().BaseModuleName(), tag)(dep) {
			modulePaths, err := getPathsFromModuleDepWithSourceFileProducer(ctx, "", dep.Name(), tag)
			if err != nil {
				reportPathError(ctx, err)
				return
			}
			expandedSrcFiles = append(expandedSrcFiles, modulePaths...)
        }
    })
    return expandedSrcFiles
}

func fileGroupPluginDeps(mctx BottomUpMutatorContext) {
    if fg, ok := mctx.Module().(*fileGroup); ok {
        for _, plugin := range fg.properties.AppendTo {
            m, t := PluginWithTag(plugin)

            mctx.AddReverseDependency(mctx.Module(), sourceOrOutputDepTag(mctx.ModuleName(), t), m)
        }
    }
}
