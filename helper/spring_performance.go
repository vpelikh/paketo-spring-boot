/*
 * Copyright 2018-2020 the original author or authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package helper

import (
	"fmt"
	"os"

	"github.com/paketo-buildpacks/libpak/bard"
	"github.com/paketo-buildpacks/libpak/sherpa"

	"github.com/paketo-buildpacks/spring-boot/v5/internal/jvmopts"
)

type SpringPerformance struct {
	Logger bard.Logger
}

func (s SpringPerformance) Execute() (map[string]string, error) {
	var values []string
	aot := sherpa.ResolveBool("BPL_SPRING_AOT_ENABLED")
	aotCacheEnabled := sherpa.ResolveBool("BPL_JVM_CDS_ENABLED") || sherpa.ResolveBool("BPL_JVM_AOTCACHE_ENABLED")
	aotCachePath := sherpa.GetEnvWithDefault("BPL_JVM_AOTCACHE", "")
	if !aot && !aotCacheEnabled && aotCachePath == "" {
		return nil, nil
	}

	if aot {
		s.Logger.Info("Spring AOT Enabled, contributing -Dspring.aot.enabled=true to JAVA_TOOL_OPTIONS")
		values = append(values, "-Dspring.aot.enabled=true")
	}

	cacheOption, cacheMessage := s.cacheOption(aotCacheEnabled, aotCachePath)
	if cacheOption != "" {
		if agent := jvmopts.FirstAgentOption(sherpa.GetEnvWithDefault("JAVA_TOOL_OPTIONS", "")); agent != "" {
			// An agent is attached before main() runs: it registers an early JVMTI ClassFileLoadHook and adds
			// java.instrument to the modules the JVM resolves at start-up, so the running JVM is not the one the
			// cache was recorded with and refuses it, noisily and to no purpose,
			//     [error][cds] CDS is disabled because early JVMTI ClassFileLoadHook is in use
			//     [error][aot] Unable to map shared spaces
			// see https://github.com/paketo-buildpacks/spring-boot/issues/561. Contributing the flag buys the dead
			// weight the user believes they enabled plus those lines, so leave it out and say why: the application
			// then comes up exactly as it would with the optimization off. JDK-8356693 (Java 25) made the recording
			// side tolerate an agent by keeping its effect out of the archive; loading that archive in a JVM that
			// attaches an agent is still unsupported, so there is nothing to fall back to.
			s.Logger.Infof("CDS & JVM AOT Cache disabled, not contributing %s to JAVA_TOOL_OPTIONS: a Java agent is attached, %s", cacheOption, agent)
			s.Logger.Info("A JVM that loads a Java agent cannot use a CDS archive or an AOT cache recorded without that same agent, see https://github.com/paketo-buildpacks/spring-boot/issues/561. Run without the agent to get the optimization back.")
		} else {
			s.Logger.Info(cacheMessage)
			values = append(values, cacheOption)
		}
	}

	opts := sherpa.AppendToEnvVar("JAVA_TOOL_OPTIONS", " ", values...)
	return map[string]string{"JAVA_TOOL_OPTIONS": opts}, nil
}

// cacheOption returns the JVM option that switches the recorded CDS archive or AOT cache on, together with the
// message that announces it. An empty option means there is nothing to contribute, which it has reported itself
// in that case.
func (s SpringPerformance) cacheOption(aotCacheEnabled bool, aotCachePath string) (string, string) {
	if aotCachePath != "" {
		return "-XX:AOTCache=" + aotCachePath,
			fmt.Sprintf("JVM AOT Cache Enabled, contributing -XX:AOTCache=%s to JAVA_TOOL_OPTIONS", aotCachePath)
	}

	if !aotCacheEnabled {
		return "", ""
	}

	applicationJsa := "application.jsa"
	applicationAot := "application.aot"

	_, errJsa := os.Stat(applicationJsa)
	if errJsa == nil {
		return "-XX:SharedArchiveFile=application.jsa",
			"Spring CDS Enabled, contributing -XX:SharedArchiveFile=application.jsa to JAVA_TOOL_OPTIONS"
	}

	_, errAot := os.Stat(applicationAot)
	if errAot == nil {
		return "-XX:AOTCache=application.aot",
			"JVM AOT Cache Enabled, contributing -XX:AOTCache=application.aot to JAVA_TOOL_OPTIONS"
	}

	s.Logger.Info("Something went wrong, neither application.jsa nor application.aot found, CDS/AOT Cache optimization disabled")
	s.Logger.Infof("Errors looking for  application.jsa and application.aot: %v - %v", errJsa, errAot)

	return "", ""
}
