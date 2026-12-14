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

// Package jvmopts knows how to read a JVM option string such as the value of $JAVA_TOOL_OPTIONS. It is shared
// between the build and the launch helper, which both have to answer the same question about the JVM the
// application runs with.
package jvmopts

import "strings"

// AgentOptions are the JVM options that load a Java agent before main() runs. Any of them registers an early
// JVMTI ClassFileLoadHook and pulls java.instrument into the modules resolved at start-up, which is exactly what
// makes a JVM unable to use an AOT cache or a CDS archive: https://bugs.openjdk.org/browse/JDK-8356693 and
// https://github.com/paketo-buildpacks/spring-boot/issues/561.
var AgentOptions = []string{"-javaagent:", "-agentlib:", "-agentpath:"}

// FirstAgentOption returns the first Java agent option found in options, a whitespace separated JVM option
// string as it appears in $JAVA_TOOL_OPTIONS, or "" when there is none. Only a whole option counts: something
// that merely mentions an agent further to the right, -Dmy.agent=-javaagent:foo for example, is not one.
// An agent whose jar path is quoted and contains spaces comes back cut at the space, which is good enough to
// name the offender in a log line.
func FirstAgentOption(options string) string {
	for _, field := range strings.Fields(options) {
		field = strings.Trim(field, `"'`)
		for _, agent := range AgentOptions {
			if strings.HasPrefix(field, agent) {
				return field
			}
		}
	}

	return ""
}
