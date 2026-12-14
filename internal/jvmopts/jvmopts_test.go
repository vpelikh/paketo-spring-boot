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

package jvmopts_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/paketo-buildpacks/spring-boot/v5/internal/jvmopts"
)

func TestFirstAgentOption(t *testing.T) {
	for _, tc := range []struct {
		name     string
		options  string
		expected string
	}{
		{
			name:     "empty",
			options:  "",
			expected: "",
		},
		{
			name:     "no agent",
			options:  "-XX:MaxDirectMemorySize=10M -Xmx151428K -XX:+UnlockDiagnosticVMOptions",
			expected: "",
		},
		{
			name:     "an option that only mentions an agent is not one",
			options:  "-Dwrapper.agent=-javaagent:/somewhere/agent.jar -Xshare:on",
			expected: "",
		},
		{
			name:     "-javaagent",
			options:  "-XX:+ExitOnOutOfMemoryError -javaagent:/layers/paketo-buildpacks_opentelemetry/opentelemetry-java/opentelemetry-javaagent.jar -XX:AOTCache=application.aot",
			expected: "-javaagent:/layers/paketo-buildpacks_opentelemetry/opentelemetry-java/opentelemetry-javaagent.jar",
		},
		{
			name:     "-agentlib, as remote debug contributes it",
			options:  "-agentlib:jdwp=transport=dt_socket,server=y,address=*:8000,suspend=n",
			expected: "-agentlib:jdwp=transport=dt_socket,server=y,address=*:8000,suspend=n",
		},
		{
			name:     "-agentpath",
			options:  "-Xms256m -agentpath:/opt/jma/libmemoryanalyzer.so=dir=/tmp",
			expected: "-agentpath:/opt/jma/libmemoryanalyzer.so=dir=/tmp",
		},
		{
			name:     "reports the first of several",
			options:  "-agentlib:jdwp=transport=dt_socket -javaagent:/a/agent.jar",
			expected: "-agentlib:jdwp=transport=dt_socket",
		},
		{
			name:     "tabs and repeated spaces separate options just as well",
			options:  "  -XX:+ExitOnOutOfMemoryError\t-javaagent:/a/agent.jar ",
			expected: "-javaagent:/a/agent.jar",
		},
		{
			name:     "quotes are stripped, an agent path quoted around spaces comes back cut at the space",
			options:  `"-javaagent:/my agents/agent.jar" -XX:AOTCache=application.aot`,
			expected: "-javaagent:/my",
		},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			Expect := NewWithT(t).Expect
			Expect(jvmopts.FirstAgentOption(tc.options)).To(Equal(tc.expected))
		})
	}
}
