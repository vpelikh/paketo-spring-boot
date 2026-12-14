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

package boot

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/paketo-buildpacks/spring-boot/v5/internal/jvmopts"
)

// JavaAgent is a Java agent the application JVM would be started with, and where the buildpack found it.
type JavaAgent struct {
	// Option is the offending JVM option, -javaagent:/layers/.../opentelemetry-javaagent.jar for example.
	Option string
	// Source names the configuration the option came from, so that the user knows what to change.
	Source string
}

// String renders the agent for a log line.
func (j JavaAgent) String() string {
	return fmt.Sprintf("%s (from %s)", j.Option, j.Source)
}

// javaToolOptionsFiles are the layer environment files a buildpack can write to put JVM options into the
// application's environment.
var javaToolOptionsFiles = []string{"JAVA_TOOL_OPTIONS", "JAVA_TOOL_OPTIONS_APPEND", "JAVA_TOOL_OPTIONS_PREPEND", "JAVA_TOOL_OPTIONS_DEFAULT"}

// layerEnvScopes are the CNB layer environment directories whose content reaches the application JVM, each with
// the phases it applies to so that a message can name where the option came from.
var layerEnvScopes = []struct{ dir, phase string }{
	{"env", "build and launch"},
	{"env.launch", "launch"},
}

// FindJavaAgent reports whether the JVM the application runs with would load a Java agent, looking through the
// configuration that reaches it: $JAVA_TOOL_OPTIONS, which the training run uses and which is contributed to the
// launch environment as well whenever an AOT cache is in play; the explicitly configured training run options;
// and the launch environment already contributed by the buildpacks that ran before this one, the OpenTelemetry
// java agent being the usual offender. Options aimed at the build container alone are left out: they do not
// reach the application, and the ones that do reach it are already visible in $JAVA_TOOL_OPTIONS here.
//
// The answer is necessarily partial: an agent buildpack ordered after this one has written nothing yet, and an
// agent added when the container starts is invisible to a build. The performance helper asks the same question
// again at start-up, where the whole picture is available.
func FindJavaAgent(javaToolOptions string, trainingRunJavaToolOptions string, layersPath string) (JavaAgent, bool) {
	for _, candidate := range []struct{ value, source string }{
		{javaToolOptions, "$JAVA_TOOL_OPTIONS"},
		{trainingRunJavaToolOptions, "$TRAINING_RUN_JAVA_TOOL_OPTIONS"},
	} {
		if option := jvmopts.FirstAgentOption(candidate.value); option != "" {
			return JavaAgent{Option: option, Source: candidate.source}, true
		}
	}

	return javaAgentInLayerEnv(layersPath)
}

// javaAgentInLayerEnv looks through the JVM options every layer already present in layersPath contributes to the
// application. Anything unreadable is skipped: a leftover or half-written layer directory must not break a build,
// and it is never a deliberate configuration the user could act on.
func javaAgentInLayerEnv(layersPath string) (JavaAgent, bool) {
	layers, err := os.ReadDir(layersPath)
	if err != nil {
		return JavaAgent{}, false
	}

	for _, layer := range layers {
		if !layer.IsDir() {
			continue
		}

		for _, scope := range layerEnvScopes {
			envDir := filepath.Join(layersPath, layer.Name(), scope.dir)

			files, err := os.ReadDir(envDir)
			if err != nil {
				continue
			}

			for _, file := range files {
				if !slices.Contains(javaToolOptionsFiles, file.Name()) {
					continue
				}

				value, err := os.ReadFile(filepath.Join(envDir, file.Name()))
				if err != nil {
					continue
				}

				if option := jvmopts.FirstAgentOption(string(value)); option != "" {
					return JavaAgent{
						Option: option,
						Source: fmt.Sprintf("the %s environment of the %q layer, contributed by a buildpack that ran before this one",
							scope.phase, layer.Name()),
					}, true
				}
			}
		}
	}

	return JavaAgent{}, false
}
