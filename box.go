package dotbox

import (
	"fmt"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

// FindPathFunc is the type of the find_path box's function.
type FindPathFunc func() string

// Config contains app's configuration.
type Config struct {
	Boxes []Box `luaconf:"boxes"`
}

// Box is a box definition.
type Box struct {
	Name     string       `luaconf:"name"`
	Base     *Box         `luaconf:"base,omitempty"`
	FindPath FindPathFunc `luaconf:"find_path"`
}

// ReadConfig reads [Config] from a Lua file. It's up to caller to call closeFunc after end reading
// configuration. Lua functions will be only valid before closing.
func ReadConfig(configFile string) (config *Config, closeFunc func() error, err error) {
	c := luaconf.New(gopher.New())

	closeFunc = c.Close

	var got Config

	c.ExposeObj(luaconf.BindModule, &got, nil)

	if err := c.SourceFile(configFile); err != nil {
		_ = closeFunc()

		return nil, nil, fmt.Errorf("could not read config: %w", err)
	}

	return &got, closeFunc, nil
}

// Inherit creates a new [Box] by taking undefined fields from base box recursively.
func (b Box) Inherit() *Box {
	if b.Base == nil {
		return &b
	}

	base := b.Base.Inherit()

	if b.Name == "" {
		b.Name = base.Name
	}

	if b.FindPath == nil {
		b.FindPath = base.FindPath
	}

	return &b
}
