// aquamarine is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// aquamarine is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with aquamarine. If not, see <http://www.gnu.org/licenses/>.
package main

import (
	_ "embed"
	"fmt"
	"log/slog"
	"os"

	"github.com/mstcl/aquamarine/v2"
	"github.com/mstcl/aquamarine/v2/internal/app"
	"github.com/mstcl/aquamarine/v2/internal/logging"
	"github.com/mstcl/aquamarine/v2/internal/player"
	"github.com/mstcl/aquamarine/v2/internal/store"
	"github.com/mstcl/aquamarine/v2/internal/subsonic"
)

func main() {
	lvl, ok := os.LookupEnv("LOG_LEVEL")
	if !ok {
		lvl = "INFO"
	}

	logger := logging.New(lvl)
	player.Logger = logger
	app.Logger = logger
	subsonic.Logger = logger
	store.Schema = aquamarine.Schema

	if err := app.Start(); err != nil {
		logger.Error("fatal", slog.String("error", fmt.Sprintf("%v", err)))

		os.Exit(1)
	}
}
