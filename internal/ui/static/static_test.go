// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package static // import "miniflux.app/v2/internal/ui/static"

import (
	"testing"

	"miniflux.app/v2/internal/model"
)

func TestEveryThemeHasAStylesheet(t *testing.T) {
	if err := GenerateStylesheetsBundles(); err != nil {
		t.Fatalf("GenerateStylesheetsBundles() returned an error: %v", err)
	}

	themes := model.Themes()
	for theme := range themes {
		if bundle, found := StylesheetBundles[theme+".css"]; !found || len(bundle.Data) == 0 {
			t.Errorf("theme %q has no stylesheet", theme)
		}
	}

	if len(StylesheetBundles) != len(themes) {
		t.Errorf("got %d stylesheets for %d themes", len(StylesheetBundles), len(themes))
	}
}
