package prepare

import (
	"log"

	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

// Steps Performed
// Create Program -> Create Shader -> Shader Source -> Compile the Shader -> Attach shader to program
// -> Link Program


func CompileShader(src string, shaderType uint32) uint32 {
	shader := gl.CreateShader(shaderType)
	csources, free := gl.Strs(src)
	gl.ShaderSource(shader, 1, csources, nil)
	free()
	gl.CompileShader(shader)

	var status int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetShaderiv(shader, gl.INFO_LOG_LENGTH, &logLength)
		logMsg := make([]byte, logLength+1)
		gl.GetShaderInfoLog(shader, logLength, nil, &logMsg[0])
		log.Fatalf("Failed to compile shader: %v", string(logMsg))
	}
	return shader
}



func CreateProgram(vs, fs uint32) uint32 {
	
	prog := gl.CreateProgram()
	gl.AttachShader(prog, vs)
	gl.AttachShader(prog, fs)
	gl.LinkProgram(prog)

	var status int32
	gl.GetProgramiv(prog, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetProgramiv(prog, gl.INFO_LOG_LENGTH, &logLength)
		logMsg := make([]byte, logLength+1)
		gl.GetProgramInfoLog(prog, logLength, nil, &logMsg[0])
		log.Fatalf("Failed to link program: %v", string(logMsg))
	}

	gl.DeleteShader(vs)
	gl.DeleteShader(fs)

	return prog
}


// shader struct and methods

type Shader struct{
	ProgramID uint32
}

func NewShader(sourceVertexShader string, sourceFragmentShader string) *Shader {
	vs := CompileShader(sourceVertexShader, gl.VERTEX_SHADER)
	fs := CompileShader(sourceFragmentShader, gl.FRAGMENT_SHADER)

	p := CreateProgram(vs, fs)
	
	return &Shader{ ProgramID: p}
}

func (s *Shader) Use(){
	gl.UseProgram(s.ProgramID)
}

func (s *Shader) getLocation(name string) int32 {
    return gl.GetUniformLocation(s.ProgramID, gl.Str(name+"\x00"))
}


func (s *Shader) SetBool(name string, value bool) {
    var v int32 = 0
    if value { v = 1 }
    gl.Uniform1i(s.getLocation(name), v)
}

func (s *Shader) SetInt(name string, value int32) {
    gl.Uniform1i(s.getLocation(name), value)
}

func (s *Shader) SetFloat(name string, value float32) {
    gl.Uniform1f(s.getLocation(name), value)
}

func (s *Shader) SetVec3(name string, value mgl32.Vec3) {
    gl.Uniform3f(
        s.getLocation(name),
        value.X(),
        value.Y(),
        value.Z(),
    )
}

func (s *Shader) SetMat4(name string, mat mgl32.Mat4) {
    gl.UniformMatrix4fv(
        s.getLocation(name),
        1,            // count
        false,        // transpose (OpenGL expects column-major)
        &mat[0],      // pointer to first element
    )
}

func CString(s string) *uint8 {
    return gl.Str(s + "\x00")
}


