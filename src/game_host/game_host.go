package game_host

import (
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
)

type GameHost struct {
	// Developer should fill in structure and NewGameHost as needed
}

func NewGameHost(host *engine.Host) *GameHost {
	return &GameHost{}
}

func (g *GameHost) MainLoaded(host *engine.Host, mainStage stages.LoadResult) {

}
