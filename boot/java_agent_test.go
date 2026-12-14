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

package boot_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/onsi/gomega"
	"github.com/sclevine/spec"

	"github.com/paketo-buildpacks/spring-boot/v5/boot"
)

func testJavaAgent(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect

		layersPath string
	)

	const agent = "-javaagent:/layers/paketo-buildpacks_opentelemetry/opentelemetry-java/opentelemetry-javaagent.jar"

	it.Before(func() {
		var err error
		layersPath, err = os.MkdirTemp("", "java-agent-layers")
		Expect(err).NotTo(HaveOccurred())
	})

	it.After(func() {
		Expect(os.RemoveAll(layersPath)).To(Succeed())
	})

	// contribute leaves behind a layer environment file exactly as another buildpack would.
	contribute := func(layer string, scope string, file string, value string) {
		dir := filepath.Join(layersPath, layer, scope)
		Expect(os.MkdirAll(dir, 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, file), []byte(value), 0644)).To(Succeed())
	}

	context("nothing attaches an agent", func() {
		it("finds nothing, not even an option that merely mentions one", func() {
			agentOption, ok := boot.FindJavaAgent("-XX:MaxDirectMemorySize=10M -Dwrapper.agent=-javaagent:/somewhere/else.jar", "", layersPath)
			Expect(ok).To(BeFalse())
			Expect(agentOption).To(Equal(boot.JavaAgent{}))
		})

		it("copes with a layers directory that is not there", func() {
			_, ok := boot.FindJavaAgent("", "", filepath.Join(layersPath, "missing"))
			Expect(ok).To(BeFalse())
		})

		it("ignores layer variables other than the JVM options, and leftovers without any", func() {
			contribute("otel", "env.launch", "OTEL_SERVICE_NAME", agent)
			contribute("helper", "env.launch", "JAVA_TOOL_OPTIONS_DELIM", "\n")
			contribute("empty-layer", "env", "SOMETHING_ELSE", "value")

			_, ok := boot.FindJavaAgent("", "", layersPath)
			Expect(ok).To(BeFalse())
		})
	})

	context("$JAVA_TOOL_OPTIONS", func() {
		it("is reported with the variable as its source", func() {
			agentOption, ok := boot.FindJavaAgent("-XX:+ExitOnOutOfMemoryError "+agent, "", layersPath)
			Expect(ok).To(BeTrue())
			Expect(agentOption.Option).To(Equal(agent))
			Expect(agentOption.Source).To(Equal("$JAVA_TOOL_OPTIONS"))
		})

		it("is preferred over everything else", func() {
			contribute("opentelemetry-java", "env.launch", "JAVA_TOOL_OPTIONS_APPEND", agent)

			agentOption, ok := boot.FindJavaAgent(agent, "-agentlib:jdwp=transport=dt_socket", layersPath)
			Expect(ok).To(BeTrue())
			Expect(agentOption.Option).To(Equal(agent))
			Expect(agentOption.Source).To(Equal("$JAVA_TOOL_OPTIONS"))
		})
	})

	context("$TRAINING_RUN_JAVA_TOOL_OPTIONS", func() {
		it("counts, because that is the JVM that records the cache", func() {
			agentOption, ok := boot.FindJavaAgent("", "-agentpath:/opt/jma/libmemoryanalyzer.so=dir=/tmp", layersPath)
			Expect(ok).To(BeTrue())
			Expect(agentOption.Option).To(Equal("-agentpath:/opt/jma/libmemoryanalyzer.so=dir=/tmp"))
			Expect(agentOption.Source).To(Equal("$TRAINING_RUN_JAVA_TOOL_OPTIONS"))
		})
	})

	context("the layers left behind by the buildpacks that ran before this one", func() {
		it("are read for the launch environment", func() {
			contribute("opentelemetry-java", "env.launch", "JAVA_TOOL_OPTIONS_APPEND", agent+"\n")

			agentOption, ok := boot.FindJavaAgent("", "", layersPath)
			Expect(ok).To(BeTrue())
			Expect(agentOption.Option).To(Equal(agent))
			Expect(agentOption.Source).To(ContainSubstring(`launch environment of the "opentelemetry-java" layer`))
		})

		it("ignores an option that only ever applies to the build container", func() {
			contribute("some-build-tool", "env.build", "JAVA_TOOL_OPTIONS_APPEND", "-javaagent:/build/only/agent.jar")

			_, ok := boot.FindJavaAgent("", "", layersPath)
			Expect(ok).To(BeFalse())
		})

		it("are read whichever way the layer spelled the variable, among several options", func() {
			for _, file := range []string{"JAVA_TOOL_OPTIONS", "JAVA_TOOL_OPTIONS_APPEND", "JAVA_TOOL_OPTIONS_PREPEND", "JAVA_TOOL_OPTIONS_DEFAULT"} {
				contribute("layer-"+file, "env", file, "-XX:+ExitOnOutOfMemoryError\n-agentlib:jdwp=transport=dt_socket,server=y,suspend=n\n")

				agentOption, ok := boot.FindJavaAgent("", "", layersPath)
				Expect(ok).To(BeTrue(), file)
				Expect(strings.HasPrefix(agentOption.Option, "-agentlib:jdwp=")).To(BeTrue(), file)
			}
		})

		it("are skipped when a leftover layer cannot be read", func() {
			Expect(os.WriteFile(filepath.Join(layersPath, "not-a-layer-dir"), []byte(agent), 0644)).To(Succeed())
			contribute("broken", "env.launch", "JAVA_TOOL_OPTIONS_APPEND", agent)
			Expect(os.Chmod(filepath.Join(layersPath, "broken", "env.launch", "JAVA_TOOL_OPTIONS_APPEND"), 0000)).To(Succeed())

			_, ok := boot.FindJavaAgent("", "", layersPath)
			Expect(ok).To(BeFalse())
		})
	})
}
