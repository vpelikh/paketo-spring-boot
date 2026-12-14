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

package helper_test

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/gomega"
	"github.com/sclevine/spec"

	"github.com/paketo-buildpacks/spring-boot/v5/helper"
)

func testSpringPerformance(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect

		s = helper.SpringPerformance{}
	)

	context("$BPL_SPRING_AOT_ENABLED and BPL_JVM_AOTCACHE_ENABLED set to false", func() {
		it.Before(func() {
			Expect(os.Setenv("BPL_SPRING_AOT_ENABLED", "false")).To(Succeed())
			Expect(os.Setenv("BPL_JVM_AOTCACHE_ENABLED", "false")).To(Succeed())
		})

		it.After(func() {
			Expect(os.Unsetenv("BPL_SPRING_AOT_ENABLED")).To(Succeed())
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE_ENABLED")).To(Succeed())
		})

		it("returns if $BPL_SPRING_AOT_ENABLED and $BPL_JVM_AOTCACHE_ENABLED are set to false", func() {
			Expect(s.Execute()).To(BeNil())
		})
	})

	context("$BPL_JVM_AOTCACHE_ENABLED set to false", func() {
		it.Before(func() {
			Expect(os.Setenv("BPL_JVM_AOTCACHE_ENABLED", "false")).To(Succeed())
			Expect(os.Setenv("BPL_SPRING_AOT_ENABLED", "true")).To(Succeed())
		})

		it.After(func() {
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE_ENABLED")).To(Succeed())
		})

		it("only configures AOT if $BPL_JVM_AOTCACHE_ENABLED is set to false", func() {
			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "-Dspring.aot.enabled=true",
			}))
		})
	})

	context("$BPL_SPRING_AOT_ENABLED set to false", func() {
		var (
			wd     string
			tmpDir string
		)

		it.Before(func() {
			Expect(os.Setenv("BPL_SPRING_AOT_ENABLED", "false")).To(Succeed())
			Expect(os.Setenv("BPL_JVM_AOTCACHE_ENABLED", "true")).To(Succeed())
			var err error
			wd, err = os.Getwd()
			Expect(err).NotTo(HaveOccurred())
			tmpDir, err = os.MkdirTemp("", "spring-performance-helper")
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(filepath.Join(tmpDir, "application.jsa"), []byte{}, 0644)).To(Succeed())
			Expect(os.Chdir(tmpDir)).To(Succeed())
		})

		it.After(func() {
			Expect(os.Unsetenv("BPL_SPRING_AOT_ENABLED")).To(Succeed())
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE_ENABLED")).To(Succeed())
			Expect(os.Chdir(wd)).To(Succeed())
			Expect(os.RemoveAll(tmpDir)).To(Succeed())
		})

		it("only configures CDS if $BPL_SPRING_AOT_ENABLED is set to false", func() {
			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "-XX:SharedArchiveFile=application.jsa",
			}))
		})
	})

	context("$BPL_SPRING_AOT_ENABLED and $BPL_JVM_AOTCACHE_ENABLED both set to true", func() {
		var (
			wd     string
			tmpDir string
		)

		it.Before(func() {
			Expect(os.Setenv("BPL_SPRING_AOT_ENABLED", "true")).To(Succeed())
			Expect(os.Setenv("BPL_JVM_AOTCACHE_ENABLED", "true")).To(Succeed())
			var err error
			wd, err = os.Getwd()
			Expect(err).NotTo(HaveOccurred())
			tmpDir, err = os.MkdirTemp("", "spring-performance-helper")
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(filepath.Join(tmpDir, "application.jsa"), []byte{}, 0644)).To(Succeed())
			Expect(os.Chdir(tmpDir)).To(Succeed())
		})

		it.After(func() {
			Expect(os.Unsetenv("BPL_SPRING_AOT_ENABLED")).To(Succeed())
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE_ENABLED")).To(Succeed())
			Expect(os.Chdir(wd)).To(Succeed())
			Expect(os.RemoveAll(tmpDir)).To(Succeed())
		})

		it("contributes configuration", func() {
			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "-Dspring.aot.enabled=true -XX:SharedArchiveFile=application.jsa",
			}))
		})
	})

	context("$BPL_JVM_AOTCACHE_ENABLED both set to true - but not .jsa file, just .aot file", func() {
		var (
			wd     string
			tmpDir string
		)

		it.Before(func() {
			Expect(os.Setenv("BPL_JVM_AOTCACHE_ENABLED", "true")).To(Succeed())
			var err error
			wd, err = os.Getwd()
			Expect(err).NotTo(HaveOccurred())
			tmpDir, err = os.MkdirTemp("", "spring-performance-helper")
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(filepath.Join(tmpDir, "application.aot"), []byte{}, 0644)).To(Succeed())
			Expect(os.Chdir(tmpDir)).To(Succeed())
		})

		it.After(func() {
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE_ENABLED")).To(Succeed())
			Expect(os.Chdir(wd)).To(Succeed())
			Expect(os.RemoveAll(tmpDir)).To(Succeed())
		})

		it("contributes configuration", func() {
			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "-XX:AOTCache=application.aot",
			}))
		})
	})

	context("$BPL_JVM_AOTCACHE_ENABLED both set to true - but not .jsa file, NOR .aot file", func() {
		it.Before(func() {
			Expect(os.Setenv("BPL_JVM_AOTCACHE_ENABLED", "true")).To(Succeed())
			//var err error
		})

		it.After(func() {
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE_ENABLED")).To(Succeed())
		})

		it("contributes configuration", func() {
			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "",
			}))
		})
	})

	context("$BPL_JVM_AOTCACHE set", func() {
		it.Before(func() {
			Expect(os.Setenv("BPL_SPRING_AOT_ENABLED", "false")).To(Succeed())
			Expect(os.Setenv("BPL_JVM_AOTCACHE", "/path/to/pre-recorded.aot")).To(Succeed())
		})

		it.After(func() {
			Expect(os.Unsetenv("BPL_SPRING_AOT_ENABLED")).To(Succeed())
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE")).To(Succeed())
		})

		it("includes -XX:AOTCache in JAVA_TOOL_OPTIONS", func() {
			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "-XX:AOTCache=/path/to/pre-recorded.aot",
			}))
		})
	})

	context("$BPL_JVM_AOTCACHE set alongside $BPL_JVM_AOTCACHE_ENABLED", func() {
		var (
			wd     string
			tmpDir string
		)

		it.Before(func() {
			Expect(os.Setenv("BPL_SPRING_AOT_ENABLED", "false")).To(Succeed())
			Expect(os.Setenv("BPL_JVM_AOTCACHE_ENABLED", "true")).To(Succeed())
			Expect(os.Setenv("BPL_JVM_AOTCACHE", "/path/to/pre-recorded.aot")).To(Succeed())
			var err error
			wd, err = os.Getwd()
			Expect(err).NotTo(HaveOccurred())
			tmpDir, err = os.MkdirTemp("", "spring-performance-helper")
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(filepath.Join(tmpDir, "application.aot"), []byte{}, 0644)).To(Succeed())
			Expect(os.Chdir(tmpDir)).To(Succeed())
		})

		it.After(func() {
			Expect(os.Unsetenv("BPL_SPRING_AOT_ENABLED")).To(Succeed())
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE_ENABLED")).To(Succeed())
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE")).To(Succeed())
			Expect(os.Chdir(wd)).To(Succeed())
			Expect(os.RemoveAll(tmpDir)).To(Succeed())
		})

		it("uses BPL_JVM_AOTCACHE over auto-detection", func() {
			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "-XX:AOTCache=/path/to/pre-recorded.aot",
			}))
		})
	})

	context("$JAVA_TOOL_OPTIONS", func() {
		var (
			wd     string
			tmpDir string
		)

		it.Before(func() {
			Expect(os.Setenv("JAVA_TOOL_OPTIONS", "test-java-tool-options")).To(Succeed())
			Expect(os.Setenv("BPL_SPRING_AOT_ENABLED", "true")).To(Succeed())
			Expect(os.Setenv("BPL_JVM_AOTCACHE_ENABLED", "true")).To(Succeed())
			var err error
			wd, err = os.Getwd()
			Expect(err).NotTo(HaveOccurred())
			tmpDir, err = os.MkdirTemp("", "spring-performance-helper")
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(filepath.Join(tmpDir, "application.jsa"), []byte{}, 0644)).To(Succeed())
			Expect(os.Chdir(tmpDir)).To(Succeed())
		})

		it.After(func() {
			Expect(os.Unsetenv("JAVA_TOOL_OPTIONS")).To(Succeed())
			Expect(os.Unsetenv("BPL_SPRING_AOT_ENABLED")).To(Succeed())
			Expect(os.Unsetenv("BPL_JVM_AOTCACHE_ENABLED")).To(Succeed())
			Expect(os.Chdir(wd)).To(Succeed())
			Expect(os.RemoveAll(tmpDir)).To(Succeed())
		})

		it("contributes configuration appended to existing $JAVA_TOOL_OPTIONS", func() {
			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "test-java-tool-options -Dspring.aot.enabled=true -XX:SharedArchiveFile=application.jsa",
			}))
		})
	})

	context("a Java agent is attached", func() {
		const options = "-XX:+ExitOnOutOfMemoryError -javaagent:/layers/paketo-buildpacks_opentelemetry/opentelemetry-java/opentelemetry-javaagent.jar"

		var (
			wd     string
			tmpDir string
		)

		it.Before(func() {
			t.Setenv("JAVA_TOOL_OPTIONS", options)

			var err error
			wd, err = os.Getwd()
			Expect(err).NotTo(HaveOccurred())
			tmpDir, err = os.MkdirTemp("", "spring-performance-agent")
			Expect(err).NotTo(HaveOccurred())
			Expect(os.Chdir(tmpDir)).To(Succeed())
		})

		it.After(func() {
			Expect(os.Chdir(wd)).To(Succeed())
			Expect(os.RemoveAll(tmpDir)).To(Succeed())
		})

		it("leaves $JAVA_TOOL_OPTIONS alone rather than pointing the JVM at the CDS archive it must refuse", func() {
			t.Setenv("BPL_SPRING_AOT_ENABLED", "false")
			t.Setenv("BPL_JVM_CDS_ENABLED", "true")
			Expect(os.WriteFile(filepath.Join(tmpDir, "application.jsa"), []byte{}, 0644)).To(Succeed())

			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": options,
			}))
		})

		it("still contributes -Dspring.aot.enabled=true, which no agent has any argument with", func() {
			t.Setenv("BPL_SPRING_AOT_ENABLED", "true")
			t.Setenv("BPL_JVM_CDS_ENABLED", "false")

			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": options + " -Dspring.aot.enabled=true",
			}))
		})

		it("skips a pre-recorded cache named by $BPL_JVM_AOTCACHE as well", func() {
			t.Setenv("BPL_SPRING_AOT_ENABLED", "false")
			t.Setenv("BPL_JVM_AOTCACHE", "/layers/paketo-buildpacks_spring-boot/performance/application.aot")

			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": options,
			}))
		})

		it("is noticed however the agent was written into $JAVA_TOOL_OPTIONS", func() {
			t.Setenv("JAVA_TOOL_OPTIONS", "-agentlib:jdwp=transport=dt_socket,server=y,address=*:8000,suspend=n")
			t.Setenv("BPL_SPRING_AOT_ENABLED", "false")
			t.Setenv("BPL_JVM_AOTCACHE_ENABLED", "true")
			Expect(os.WriteFile(filepath.Join(tmpDir, "application.aot"), []byte{}, 0644)).To(Succeed())

			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "-agentlib:jdwp=transport=dt_socket,server=y,address=*:8000,suspend=n",
			}))
		})

		it("does not hide the optimization when $JAVA_TOOL_OPTIONS only mentions an agent", func() {
			t.Setenv("JAVA_TOOL_OPTIONS", "-Dwrapper.agent=-javaagent:/somewhere/else.jar")
			t.Setenv("BPL_SPRING_AOT_ENABLED", "false")
			t.Setenv("BPL_JVM_AOTCACHE_ENABLED", "true")
			Expect(os.WriteFile(filepath.Join(tmpDir, "application.aot"), []byte{}, 0644)).To(Succeed())

			Expect(s.Execute()).To(Equal(map[string]string{
				"JAVA_TOOL_OPTIONS": "-Dwrapper.agent=-javaagent:/somewhere/else.jar -XX:AOTCache=application.aot",
			}))
		})
	})

}
