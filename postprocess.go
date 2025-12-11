package main

import (
	"fmt"
	"io/ioutil"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// PostProcessing manages shader-based post-processing effects
type PostProcessing struct {
	postProcessShader rl.Shader
	skyboxShader      rl.Shader
	renderTexture     rl.RenderTexture2D
	enabled           bool
}

// NewPostProcessing creates and initializes the post-processing system
func NewPostProcessing() *PostProcessing {
	pp := &PostProcessing{
		enabled: false, // Disable post-processing to test base game
	}

	// Create render texture for post-processing
	pp.renderTexture = rl.LoadRenderTexture(ScreenWidth, ScreenHeight)

	// Load shaders
	// pp.loadShaders() // Disabled for testing

	return pp
}

func (pp *PostProcessing) loadShaders() {
	// Try to load post-processing shader
	pp.postProcessShader = rl.LoadShader("", "shaders/postprocess.frag")
	if pp.postProcessShader.ID == 0 {
		fmt.Println("WARNING: Post-processing shader failed to load, disabling post-processing")
		pp.enabled = false
		return
	}

	fmt.Println("Post-processing shader loaded successfully")

	// Skybox shader disabled for now (requires more complex setup)
	// pp.skyboxShader = rl.LoadShader("shaders/skybox.vert", "shaders/skybox.frag")
}

// BeginTextureMode starts rendering to the offscreen texture
func (pp *PostProcessing) BeginTextureMode() {
	if pp.enabled {
		rl.BeginTextureMode(pp.renderTexture)
	}
}

// EndTextureMode finishes rendering to the offscreen texture
func (pp *PostProcessing) EndTextureMode() {
	if pp.enabled {
		rl.EndTextureMode()
	}
}

// ApplyPostProcessing applies post-processing effects to the rendered scene
func (pp *PostProcessing) ApplyPostProcessing(airship *Airship, sandstorm *SandstormSystem, camera *rl.Camera3D) {
	if !pp.enabled {
		// Fallback: just draw the render texture without post-processing
		rl.DrawTextureRec(
			pp.renderTexture.Texture,
			rl.NewRectangle(0, 0, float32(pp.renderTexture.Texture.Width), -float32(pp.renderTexture.Texture.Height)),
			rl.NewVector2(0, 0),
			rl.White,
		)
		return
	}

	// Set shader uniforms
	timeLoc := rl.GetShaderLocation(pp.postProcessShader, "time")
	rl.SetShaderValue(pp.postProcessShader, timeLoc, []float32{float32(rl.GetTime())}, rl.ShaderUniformFloat)

	resolutionLoc := rl.GetShaderLocation(pp.postProcessShader, "resolution")
	rl.SetShaderValue(pp.postProcessShader, resolutionLoc, []float32{float32(ScreenWidth), float32(ScreenHeight)}, rl.ShaderUniformVec2)

	sandstormLoc := rl.GetShaderLocation(pp.postProcessShader, "sandstormIntensity")
	rl.SetShaderValue(pp.postProcessShader, sandstormLoc, []float32{sandstorm.Intensity}, rl.ShaderUniformFloat)

	cameraPosLoc := rl.GetShaderLocation(pp.postProcessShader, "cameraPos")
	rl.SetShaderValue(pp.postProcessShader, cameraPosLoc, []float32{camera.Position.X, camera.Position.Y, camera.Position.Z}, rl.ShaderUniformVec3)

	// Draw fullscreen quad with post-processing shader
	rl.BeginShaderMode(pp.postProcessShader)

	rl.DrawTextureRec(
		pp.renderTexture.Texture,
		rl.NewRectangle(0, 0, float32(pp.renderTexture.Texture.Width), -float32(pp.renderTexture.Texture.Height)),
		rl.NewVector2(0, 0),
		rl.White,
	)

	rl.EndShaderMode()
}

// RenderSkybox renders the atmospheric scattering skybox
func (pp *PostProcessing) RenderSkybox(airship *Airship, camera *rl.Camera3D) {
	// Use simple skybox for now (shader skybox requires more complex setup)
	drawSkybox(airship)
}

// drawSkyboxCube draws a large cube for the skybox
func drawSkyboxCube() {
	size := float32(1000.0)

	rl.DrawCube(rl.Vector3{X: 0, Y: 0, Z: 0}, size, size, size, rl.White)
}

// Close cleans up resources
func (pp *PostProcessing) Close() {
	rl.UnloadRenderTexture(pp.renderTexture)
	rl.UnloadShader(pp.postProcessShader)
	rl.UnloadShader(pp.skyboxShader)
}

// Helper function to load shader from file
func loadShaderFromFile(vsFileName, fsFileName string) (rl.Shader, error) {
	var vsCode, fsCode string

	if vsFileName != "" {
		data, err := ioutil.ReadFile(vsFileName)
		if err != nil {
			return rl.Shader{}, fmt.Errorf("failed to read vertex shader: %v", err)
		}
		vsCode = string(data)
	}

	if fsFileName != "" {
		data, err := ioutil.ReadFile(fsFileName)
		if err != nil {
			return rl.Shader{}, fmt.Errorf("failed to read fragment shader: %v", err)
		}
		fsCode = string(data)
	}

	// raylib expects null-terminated strings
	if vsCode != "" && !strings.HasSuffix(vsCode, "\x00") {
		vsCode += "\x00"
	}
	if fsCode != "" && !strings.HasSuffix(fsCode, "\x00") {
		fsCode += "\x00"
	}

	return rl.LoadShaderFromMemory(vsCode, fsCode), nil
}
