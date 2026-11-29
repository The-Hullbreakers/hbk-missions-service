package dynamodb_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

func TestLocalBackfillManifestsIgnoreUnrelatedCatalogSidecars(t *testing.T) {
	t.Parallel()
	// Arrange
	dir := t.TempDir()
	legacyFiles := []string{
		"pvp-air-v4.en.json",
		"pvp-duel-v4.en.json",
		"pvp-fps-v4.en.json",
		"racing-snake-pit-arrow-v4.en.json",
		"racing-snake-pit-gladius-v4.en.json",
		"racing-the-icebreaker-arrow-v4.en.json",
		"racing-the-icebreaker-gladius-v4.en.json",
		"racing-yadar-valley-arrow-v4.en.json",
		"racing-yadar-valley-gladius-v4.en.json",
	}
	for _, name := range legacyFiles {
		record := reviewedLocalFixture()
		record.DefinitionCode = "legacy-" + name[:len(name)-len(".en.json")] + "-record"
		record.DefinitionVersion = "4"
		content, err := json.Marshal(map[string]any{"translations": []missiondynamo.ReviewedMissionTranslation{record}})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), content, 0600))
	}
	team := reviewedLocalFixture()
	team.DefinitionCode = "team-live-tsg-nyx"
	teamContent, err := json.Marshal(map[string]any{"translations": []missiondynamo.ReviewedMissionTranslation{team}})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "team-missions-v1.en.json"), teamContent, 0600))

	// Act
	loaded, err := missiondynamo.LoadLocalBackfillTranslationManifests(dir)

	// Assert
	require.NoError(t, err)
	expected := make([]string, 0, len(legacyFiles))
	for _, name := range legacyFiles {
		expected = append(expected, "legacy-"+name[:len(name)-len(".en.json")]+"-record")
	}
	actual := make([]string, 0, len(loaded))
	for _, record := range loaded {
		actual = append(actual, record.DefinitionCode)
	}
	assert.ElementsMatch(t, expected, actual)
}
