package main

import (
	"fmt"
	"game/prepare"
	"unsafe"

	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/mathgl/mgl32"
)

const (
	WIDTH  = 800
	HEIGHT = 600
)

var deltaTime = 0.0
var lastFrame = 0.0

var vertices = []float32{
    // positions          // normals           // texture coords
    -0.5, -0.5, -0.5,    0.0, 0.0, -1.0,     0.0, 0.0,
     0.5, -0.5, -0.5,    0.0, 0.0, -1.0,     1.0, 0.0,
     0.5,  0.5, -0.5,    0.0, 0.0, -1.0,     1.0, 1.0,
     0.5,  0.5, -0.5,    0.0, 0.0, -1.0,     1.0, 1.0,
    -0.5,  0.5, -0.5,    0.0, 0.0, -1.0,     0.0, 1.0,
    -0.5, -0.5, -0.5,    0.0, 0.0, -1.0,     0.0, 0.0,

    -0.5, -0.5,  0.5,    0.0, 0.0, 1.0,      0.0, 0.0,
     0.5, -0.5,  0.5,    0.0, 0.0, 1.0,      1.0, 0.0,
     0.5,  0.5,  0.5,    0.0, 0.0, 1.0,      1.0, 1.0,
     0.5,  0.5,  0.5,    0.0, 0.0, 1.0,      1.0, 1.0,
    -0.5,  0.5,  0.5,    0.0, 0.0, 1.0,      0.0, 1.0,
    -0.5, -0.5,  0.5,    0.0, 0.0, 1.0,      0.0, 0.0,

    -0.5,  0.5,  0.5,    -1.0, 0.0, 0.0,     1.0, 0.0,
    -0.5,  0.5, -0.5,    -1.0, 0.0, 0.0,     1.0, 1.0,
    -0.5, -0.5, -0.5,    -1.0, 0.0, 0.0,     0.0, 1.0,
    -0.5, -0.5, -0.5,    -1.0, 0.0, 0.0,     0.0, 1.0,
    -0.5, -0.5,  0.5,    -1.0, 0.0, 0.0,     0.0, 0.0,
    -0.5,  0.5,  0.5,    -1.0, 0.0, 0.0,     1.0, 0.0,

     0.5,  0.5,  0.5,    1.0, 0.0, 0.0,      1.0, 0.0,
     0.5,  0.5, -0.5,    1.0, 0.0, 0.0,      1.0, 1.0,
     0.5, -0.5, -0.5,    1.0, 0.0, 0.0,      0.0, 1.0,
     0.5, -0.5, -0.5,    1.0, 0.0, 0.0,      0.0, 1.0,
     0.5, -0.5,  0.5,    1.0, 0.0, 0.0,      0.0, 0.0,
     0.5,  0.5,  0.5,    1.0, 0.0, 0.0,      1.0, 0.0,

    -0.5, -0.5, -0.5,    0.0, -1.0, 0.0,     0.0, 1.0,
     0.5, -0.5, -0.5,    0.0, -1.0, 0.0,     1.0, 1.0,
     0.5, -0.5,  0.5,    0.0, -1.0, 0.0,     1.0, 0.0,
     0.5, -0.5,  0.5,    0.0, -1.0, 0.0,     1.0, 0.0,
    -0.5, -0.5,  0.5,    0.0, -1.0, 0.0,     0.0, 0.0,
    -0.5, -0.5, -0.5,    0.0, -1.0, 0.0,     0.0, 1.0,

    -0.5,  0.5, -0.5,    0.0, 1.0, 0.0,      0.0, 1.0,
     0.5,  0.5, -0.5,    0.0, 1.0, 0.0,      1.0, 1.0,
     0.5,  0.5,  0.5,    0.0, 1.0, 0.0,      1.0, 0.0,
     0.5,  0.5,  0.5,    0.0, 1.0, 0.0,      1.0, 0.0,
    -0.5,  0.5,  0.5,    0.0, 1.0, 0.0,      0.0, 0.0,
    -0.5,  0.5, -0.5,    0.0, 1.0, 0.0,      0.0, 1.0,
}


// processInput now sets window.ShouldClose on ESC and forwards movement to camera
func processInput(window *glfw.Window, camera *prepare.Camera, deltaTime float32) {
	if window.GetKey(glfw.KeyEscape) == glfw.Press {
		window.SetShouldClose(true)
	}

	if window.GetKey(glfw.KeyW) == glfw.Press {
		camera.ProcessKeyboard(prepare.FORWARD, deltaTime)
	}

	if window.GetKey(glfw.KeyS) == glfw.Press {
		camera.ProcessKeyboard(prepare.BACKWARD, deltaTime)
	}

	if window.GetKey(glfw.KeyA) == glfw.Press {
		camera.ProcessKeyboard(prepare.LEFT, deltaTime)
	}

	if window.GetKey(glfw.KeyD) == glfw.Press {
		camera.ProcessKeyboard(prepare.RIGHT, deltaTime)
	}
}

func main() {
	// Initialize GLFW, create window and OpenGL context
	window := prepare.Init(WIDTH, HEIGHT, "OpenGL Cube Example")
	defer prepare.Terminate()

	
	// Enable depth testing
	gl.Enable(gl.DEPTH_TEST)

	// Load shaders (ReadShaderFromFile returns (string, error))
	lightVertex, errLightVertex := prepare.ReadShaderFromFile("./shaders/light_cube.vs")
	lightFragment, errLightFragment := prepare.ReadShaderFromFile("./shaders/light_cube.fs")
	colorsVertex, errColorsVertex := prepare.ReadShaderFromFile("./shaders/colors.vs")
	colorsFragment, errColorsFragment := prepare.ReadShaderFromFile("./shaders/colors.fs")

	if errLightVertex != nil {
		panic("Failed to load light vertex shader: " + errLightVertex.Error())
	}
	if errLightFragment != nil {
		panic("Failed to load light fragment shader: " + errLightFragment.Error())
	}
	if errColorsVertex != nil {
		panic("Failed to load colors vertex shader: " + errColorsVertex.Error())
	}
	if errColorsFragment != nil {
		panic("Failed to load colors fragment shader: " + errColorsFragment.Error())
	}

	shaderLight := prepare.NewShader(lightVertex, lightFragment)
	shaderColors := prepare.NewShader(colorsVertex, colorsFragment)

	// Camera and light
	camera := prepare.NewCamera()
	camera.Position = mgl32.Vec3{0.0, 0.0, 3.0}
	lightPos := mgl32.Vec3{1.2, 1.0, 2.0}

	// VAO & VBO
	var cubeVAO, VBO uint32
	var lightCubeVAO uint32

	gl.GenVertexArrays(1, &cubeVAO)
	gl.GenBuffers(1, &VBO)

	// Cleanup resources on exit
	defer func() {
		gl.DeleteVertexArrays(1, &cubeVAO)
		gl.DeleteVertexArrays(1, &lightCubeVAO)
		gl.DeleteBuffers(1, &VBO)
	}()

	// Setup cube VAO
	gl.BindVertexArray(cubeVAO)

	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	// size in bytes = number of floats * 4
	gl.BufferData(gl.ARRAY_BUFFER, int(len(vertices))*4, unsafe.Pointer(&vertices[0]), gl.STATIC_DRAW)

	// position attribute (3 floats, tightly packed)
	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 8*4, gl.PtrOffset(0))    // position
	gl.EnableVertexAttribArray(0)

	gl.VertexAttribPointer(1, 3, gl.FLOAT, false, 8*4, gl.PtrOffset(3*4))  // normal  
	gl.EnableVertexAttribArray(1)
	

	gl.VertexAttribPointer(2, 2, gl.FLOAT, false, 8*4, gl.PtrOffset(6*4))  // texture coords
	gl.EnableVertexAttribArray(2)


	// lightCube VAO uses same VBO
	gl.GenVertexArrays(1, &lightCubeVAO)
	gl.BindVertexArray(lightCubeVAO)
	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)

	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 8*4, gl.PtrOffset(0))    // position only
	gl.EnableVertexAttribArray(0)

	// Projection matrix (static here)
	projection := mgl32.Perspective(
		mgl32.DegToRad(45.0),
		float32(WIDTH)/float32(HEIGHT),
		0.1, 100,
	)

	// Main loop
	for !window.ShouldClose() {

		// 1) time
		currentFrame := glfw.GetTime()
		deltaTime = currentFrame - lastFrame
		lastFrame = currentFrame

		// 2) poll events (updates keyboard state)
		glfw.PollEvents()

		// 3) process input
		processInput(window, camera, float32(deltaTime))

		// 4) clear color + depth
		prepare.Clear(0.1, 0.1, 0.1, 1.0)
		gl.Clear(gl.DEPTH_BUFFER_BIT)

		// 5) update camera-dependent matrices per-frame
		view := camera.GetViewMatrix()

		// Draw colored cube
		shaderColors.Use()
		shaderColors.SetVec3("objectColor", mgl32.Vec3{1.0, 0.5, 0.31})
		shaderColors.SetVec3("lightColor", mgl32.Vec3{1.0, 1.0, 1.0})
		shaderColors.SetMat4("projection", projection)
		shaderColors.SetMat4("view", view)
		shaderColors.SetVec3("lightPos", lightPos)
		shaderColors.SetVec3("viewPos", camera.Position) // for specular light calculation

		model := mgl32.Ident4()
		shaderColors.SetMat4("model", model)

		gl.BindVertexArray(cubeVAO)
		gl.DrawArrays(gl.TRIANGLES, 0, 36)

		// Draw light cube
		shaderLight.Use()
		shaderLight.SetMat4("projection", projection)
		shaderLight.SetMat4("view", view)
		
		

		model = mgl32.Ident4()
		model = model.Mul4(mgl32.Translate3D(lightPos.X(), lightPos.Y(), lightPos.Z()))
		model = model.Mul4(mgl32.Scale3D(0.2, 0.2, 0.2))
		shaderLight.SetMat4("model", model)

		gl.BindVertexArray(lightCubeVAO)
		gl.DrawArrays(gl.TRIANGLES, 0, 36)

		// 6) swap buffers
		window.SwapBuffers()
	}

	fmt.Println("Exiting cleanly")
}
