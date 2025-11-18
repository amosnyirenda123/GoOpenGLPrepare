package examples

import (
	"game/prepare"
	"unsafe"

	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/mathgl/mgl32"
)

const (
	width        = 640
	height       = 480
	cubeVertices = 36
	radius float64 = 20.0

)


//Camera System

var cameraPos 	= mgl32.Vec3{ 0.0,  0.0,  3.0 }
var cameraFront = mgl32.Vec3{ 0.0,  0.0, -1.0 }
var cameraUp 	= mgl32.Vec3{ 0.0,  1.0,  0.0 }
var deltaTime	= 0.0
var lastFrame	= 0.0

// Each vertex: x,y,z + r,g,b
type point6 = [6]float32

var points [cubeVertices]point6

// 8 cube corners + color
var vertexPositions = [8][6]float32  {
    {-0.5, -0.5, -0.5,  1, 0, 0}, // 0
    { 0.5, -0.5, -0.5,  0, 1, 0}, // 1
    { 0.5,  0.5, -0.5,  0, 0, 1}, // 2
    {-0.5,  0.5, -0.5,  1, 1, 0}, // 3
    {-0.5, -0.5,  0.5,  1, 0, 1}, // 4
    { 0.5, -0.5,  0.5,  0, 1, 1}, // 5
    { 0.5,  0.5,  0.5,  1, 1, 1}, // 6
    {-0.5,  0.5,  0.5,  0, 0, 0},  // 7
};

var idx int = 0


func quad(a, b, c, d int) {
	points[idx] = vertexPositions[a]
	idx++
	points[idx] = vertexPositions[b]
	idx++
	points[idx] = vertexPositions[c]
	idx++
	points[idx] = vertexPositions[a]
	idx++
	points[idx] = vertexPositions[c]
	idx++
	points[idx] = vertexPositions[d]
	idx++
}

// Fill points array for cube
func buildCube() {
	quad(1, 0, 3, 2) // back
	quad(2, 3, 7, 6) // top
	quad(3, 0, 4, 7) // left
	quad(6, 5, 1, 2) // right
	quad(4, 5, 6, 7) // front
	quad(5, 4, 0, 1) // bottom
}

func processInputBasic(window *glfw.Window, deltaTime float32){
	var cameraSpeed float32 = 2.5 * deltaTime

	if window.GetKey(glfw.KeyW) == glfw.Press {
		cameraPos = cameraPos.Add(cameraFront.Mul(cameraSpeed))
	}

	if window.GetKey(glfw.KeyS) == glfw.Press {
		cameraPos = cameraPos.Sub(cameraFront.Mul(cameraSpeed))
	}

	if window.GetKey(glfw.KeyA) == glfw.Press {
		cameraPos = cameraPos.Sub(cameraFront.Cross(cameraUp).Normalize().Mul(cameraSpeed))
	}

	if window.GetKey(glfw.KeyD) == glfw.Press {
		cameraPos = cameraPos.Add(cameraFront.Cross(cameraUp).Normalize().Mul(cameraSpeed))
	}
	
}



func main() {
	// Build cube data
	buildCube()

	window := prepare.Init(width, height, "OpenGL Cube Example")
	defer prepare.Terminate()

	// VAO & VBO
	var VAO, VBO uint32
	gl.GenVertexArrays(1, &VAO)
	gl.GenBuffers(1, &VBO)

	gl.BindVertexArray(VAO)

	// Upload vertex data
	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	gl.BufferData(gl.ARRAY_BUFFER, int(unsafe.Sizeof(points)), unsafe.Pointer(&points[0][0]), gl.STATIC_DRAW)

	// Setup vertex attributes
	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 6*4, gl.PtrOffset(0))    // position
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointer(1, 3, gl.FLOAT, false, 6*4, gl.PtrOffset(3*4))  // color
	gl.EnableVertexAttribArray(1)

	dataVertex, errVertex := prepare.ReadShaderFromFile("./shaders/vertex.vs")
	dataFragment, errFragment := prepare.ReadShaderFromFile("./shaders/fragment.fs")
	
	var shader *prepare.Shader;

	if errVertex == nil && errFragment == nil {
		shader = prepare.NewShader(dataVertex, dataFragment)
		shader.Use()
		
	}else {
		panic("Could not read all obligatory shaders.")
	}

	// Compile and use shader
	

	// cameraPosition 		:= mgl32.Vec3{ 0.0,  0.0,  0.0}
	// cameraTarget   		:= mgl32.Vec3{ 0.0,  0.0,  0.0}
	// cameraDirection 	:= cameraPosition.Sub(cameraTarget).Normalize() 
	// worldUp				:= mgl32.Vec3{ 0.0, 1.0, 0.0 } // To help in getting the x direction
	// cameraRight			:= worldUp.Cross(cameraDirection).Normalize() //x-direction
	// cameraUp			:= cameraDirection.Cross(cameraRight)

	// cameraDirection, cameraUp and cameraRight form a coordinate space 
	// LookAt matrix:	Rx, Ry,	Rz 	0
	//					Ux, Uy, Uz	0
	//					Dx, Dy, Dz	0
	//					0	0	0	1
	// R: Right, U: Up, D: Direction
	// We then add a translation (no change in position since x:0, y:0, z:0)
	// LookAt * arbitrary position transforms the arbitrary position into the coordinate space defined by the lookAt matrix
	//
	// LookAt matrix:	Rx, Ry,	Rz 	0		1	0	0	-Px
	//					Ux, Uy, Uz	0	*	0	1	0	-Py
	//					Dx, Dy, Dz	0		0	0	1	-Pz
	//					0	0	0	1		0	0	0	1
	// P: Camera Position
	// The above calculation transforms the camera into the coordinate space defined by lookAt matrix
	// LookAt matrix creates a view matrix that looks at a particular target

	

	//Camera / MVP setup
	model := mgl32.HomogRotate3DY(mgl32.DegToRad(25))

	projection := mgl32.Perspective(
			mgl32.DegToRad(45),
			float32(width)/float32(height),
			0.1, 100,
	)


	for !window.ShouldClose() {

		// 1. Calculate deltaTime FIRST
		currentFrame := glfw.GetTime()
		deltaTime = currentFrame - lastFrame // for normalcy as it will be multiplied by velocities
		lastFrame = currentFrame

		// 2. Poll events
		glfw.PollEvents()

		// 3. Handle input using delta-time
		processInputBasic(window, float32(deltaTime))

		// 4. View & projection matrices
		view := mgl32.LookAtV(
			cameraPos,
			cameraPos.Add(cameraFront),
			cameraUp,
		)

		mvp := projection.Mul4(view).Mul4(model)
		shader.SetMat4("uMVP", mvp)

		// 5. Clear and draw
		prepare.Clear(0.1, 0.1, 0.1, 1.0)

		gl.BindVertexArray(VAO)
		gl.DrawArrays(gl.TRIANGLES, 0, cubeVertices)

		// 6. Swap buffers
		window.SwapBuffers()
	}
}
