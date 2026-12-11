package maven

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_loadConfiguration_v4(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "maven_install.json")
	require.NoError(t, os.WriteFile(filename, []byte(`{
		"version": "4",
		"artifacts": [
			["com.example:service:1.2.3", "abc", 1],
			["com.example:service:1.2.3:test-fixtures", "def", 2, {"requests": [{}]}],
			["com.example:archive:2.0@zip", "ghi", 3],
			["com.example:archive:2.0:schemas@zip", "jkl", 4],
			["com.example:bom:3.0", null, 5]
		],
		"dependencies": {"com.example:service": ["com.example:archive:zip"]},
		"packages": {"com.example:service": ["com.example.api"]}
	}`), 0600))
	cfg, err := loadConfiguration(filename)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{
		"com.example:service", "com.example:service:jar:test-fixtures",
		"com.example:archive:zip", "com.example:archive:zip:schemas", "com.example:bom",
	}, cfg.ListDependencies())
	require.Equal(t, "com.example:service:1.2.3", cfg.GetDependencyCoordinates("com.example:service"))
	require.Equal(t, "com.example:service:jar:test-fixtures:1.2.3", cfg.GetDependencyCoordinates("com.example:service:jar:test-fixtures"))
	require.Equal(t, "com.example:archive:zip:schemas:2.0", cfg.GetDependencyCoordinates("com.example:archive:zip:schemas"))
	require.Equal(t, []string{"com.example:archive:zip"}, cfg.ListDirectDependencies("com.example:service"))
	require.Equal(t, []string{"com.example.api"}, cfg.ListDependencyPackages("com.example:service"))
}

func Test_loadConfiguration_v4_rejectsInvalidRecords(t *testing.T) {
	for _, artifacts := range []string{
		`[["com.example:service:1.0", "abc"]]`,
		`[["com.example:service", "abc", 1]]`,
		`[["com.example::1.0", "abc", 1]]`,
		`[["com.example:service:1.0@", "abc", 1]]`,
		`[["com.example:service:1.0@zip@jar", "abc", 1]]`,
		`[["com.example:service:1.0", "abc", 1], ["com.example:service:2.0", "def", 2]]`,
	} {
		t.Run(artifacts, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "maven_install.json")
			require.NoError(t, os.WriteFile(filename, []byte(`{"version":"4","artifacts":`+artifacts+`}`), 0600))
			_, err := loadConfiguration(filename)
			require.Error(t, err)
		})
	}
}

func Test_loadConfiguration_v1(t *testing.T) {
	cfg, err := loadConfiguration("testdata/v1_maven_install.json")
	require.NoError(t, err)

	require.ElementsMatch(t, cfg.ListDependencies(), []string{
		"com.google.code.findbugs:jsr305:3.0.2",
		"com.google.errorprone:error_prone_annotations:2.11.0",
		"com.google.guava:failureaccess:1.0.1",
		"com.google.guava:guava:31.1-jre",
		"com.google.guava:listenablefuture:9999.0-empty-to-avoid-conflict-with-guava",
		"com.google.j2objc:j2objc-annotations:1.3",
		"org.checkerframework:checker-qual:3.12.0",
	})

	require.Equal(t, cfg.GetDependencyCoordinates("com.google.guava:guava:31.1-jre"), "com.google.guava:guava:31.1-jre")
	require.ElementsMatch(t, cfg.ListDirectDependencies("com.google.guava:guava:31.1-jre"), []string{
		"com.google.code.findbugs:jsr305:3.0.2",
		"com.google.errorprone:error_prone_annotations:2.11.0",
		"com.google.guava:failureaccess:1.0.1",
		"com.google.guava:listenablefuture:9999.0-empty-to-avoid-conflict-with-guava",
		"com.google.j2objc:j2objc-annotations:1.3",
		"org.checkerframework:checker-qual:3.12.0",
	})

	require.ElementsMatch(t, cfg.ListDependencyPackages("com.google.guava:guava:31.1-jre"), []string{
		"com.google.common.annotations",
		"com.google.common.base.internal",
		"com.google.common.base",
		"com.google.common.cache",
		"com.google.common.collect",
		"com.google.common.escape",
		"com.google.common.eventbus",
		"com.google.common.graph",
		"com.google.common.hash",
		"com.google.common.html",
		"com.google.common.io",
		"com.google.common.math",
		"com.google.common.net",
		"com.google.common.primitives",
		"com.google.common.reflect",
		"com.google.common.util.concurrent",
		"com.google.common.xml",
		"com.google.thirdparty.publicsuffix",
	})
}

func Test_loadConfiguration_v2(t *testing.T) {
	cfg, err := loadConfiguration("testdata/v2_maven_install.json")
	require.NoError(t, err)

	require.ElementsMatch(t, cfg.ListDependencies(), []string{
		"com.google.code.findbugs:jsr305",
		"com.google.errorprone:error_prone_annotations",
		"com.google.guava:failureaccess",
		"com.google.guava:guava",
		"com.google.guava:listenablefuture",
		"com.google.j2objc:j2objc-annotations",
		"org.checkerframework:checker-qual",
	})

	require.Equal(t, cfg.GetDependencyCoordinates("com.google.guava:guava"), "com.google.guava:guava:31.1-jre")
	require.ElementsMatch(t, cfg.ListDirectDependencies("com.google.guava:guava"), []string{
		"com.google.code.findbugs:jsr305",
		"com.google.errorprone:error_prone_annotations",
		"com.google.guava:failureaccess",
		"com.google.guava:listenablefuture",
		"com.google.j2objc:j2objc-annotations",
		"org.checkerframework:checker-qual",
	})

	require.ElementsMatch(t, cfg.ListDependencyPackages("com.google.guava:guava"), []string{
		"com.google.common.annotations",
		"com.google.common.base.internal",
		"com.google.common.base",
		"com.google.common.cache",
		"com.google.common.collect",
		"com.google.common.escape",
		"com.google.common.eventbus",
		"com.google.common.graph",
		"com.google.common.hash",
		"com.google.common.html",
		"com.google.common.io",
		"com.google.common.math",
		"com.google.common.net",
		"com.google.common.primitives",
		"com.google.common.reflect",
		"com.google.common.util.concurrent",
		"com.google.common.xml",
		"com.google.thirdparty.publicsuffix",
	})
}

func Test_loadConfiguration_v3(t *testing.T) {
	cfg, err := loadConfiguration("testdata/v3_maven_install.json")
	require.NoError(t, err)

	require.ElementsMatch(t, cfg.ListDependencies(), []string{
		"com.google.code.findbugs:jsr305",
		"com.google.errorprone:error_prone_annotations",
		"com.google.guava:failureaccess",
		"com.google.guava:guava",
		"com.google.guava:listenablefuture",
		"com.google.j2objc:j2objc-annotations",
		"org.checkerframework:checker-qual",
	})

	require.Equal(t, cfg.GetDependencyCoordinates("com.google.guava:guava"), "com.google.guava:guava:31.1-jre")
	require.ElementsMatch(t, cfg.ListDirectDependencies("com.google.guava:guava"), []string{
		"com.google.code.findbugs:jsr305",
		"com.google.errorprone:error_prone_annotations",
		"com.google.guava:failureaccess",
		"com.google.guava:listenablefuture",
		"com.google.j2objc:j2objc-annotations",
		"org.checkerframework:checker-qual",
	})

	require.ElementsMatch(t, cfg.ListDependencyPackages("com.google.guava:guava"), []string{
		"com.google.common.annotations",
		"com.google.common.base.internal",
		"com.google.common.base",
		"com.google.common.cache",
		"com.google.common.collect",
		"com.google.common.escape",
		"com.google.common.eventbus",
		"com.google.common.graph",
		"com.google.common.hash",
		"com.google.common.html",
		"com.google.common.io",
		"com.google.common.math",
		"com.google.common.net",
		"com.google.common.primitives",
		"com.google.common.reflect",
		"com.google.common.util.concurrent",
		"com.google.common.xml",
		"com.google.thirdparty.publicsuffix",
	})
}
