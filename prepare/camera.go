package prepare

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

const (
	FORWARD uint32 = iota + 100
	BACKWARD
	LEFT
	RIGHT
)

const (
	// Default values based on LearnOpenGL
	YAW         float32 = -90.0
	PITCH       float32 = 0.0
	SPEED       float32 = 2.5
	SENSITIVITY float32 = 0.1
	ZOOM        float32 = 45.0
)

type Camera struct {
	// Camera Attributes
	Position mgl32.Vec3
	Front    mgl32.Vec3
	Up       mgl32.Vec3
	Right    mgl32.Vec3
	WorldUp  mgl32.Vec3

	// Euler Angles
	Yaw   float32
	Pitch float32

	// Camera Options
	MovementSpeed    float32
	MouseSensitivity float32
	Zoom             float32
}

func NewCamera() *Camera {
	camera := Camera{
		Position:         mgl32.Vec3{0.0, 0.0, 3.0},
		WorldUp:          mgl32.Vec3{0.0, 1.0, 0.0},
		Front:            mgl32.Vec3{0.0, 0.0, -1.0},
		Yaw:              YAW,
		Pitch:            PITCH,
		MovementSpeed:    SPEED,
		MouseSensitivity: SENSITIVITY,
		Zoom:             ZOOM,
	}

	camera.updateCameraVectors()
	return &camera
}

func NewCameraV2(position, worldUp, front mgl32.Vec3, yaw, pitch float32) *Camera {
	camera := Camera{
		Position:         position,
		WorldUp:          worldUp,
		Front:            front,
		Yaw:              yaw,
		Pitch:            pitch,
		MovementSpeed:    SPEED,
		MouseSensitivity: SENSITIVITY,
		Zoom:             ZOOM,
	}

	camera.updateCameraVectors()
	return &camera
}

// ------------------ MOVEMENT ------------------------

func (camera *Camera) ProcessKeyboard(direction uint32, deltaTime float32) {
	velocity := camera.MovementSpeed * deltaTime

	switch direction {
	case FORWARD:
		camera.Position = camera.Position.Add(camera.Front.Mul(velocity))
	case BACKWARD:
		camera.Position = camera.Position.Sub(camera.Front.Mul(velocity))
	case LEFT:
		camera.Position = camera.Position.Sub(camera.Right.Mul(velocity))
	case RIGHT:
		camera.Position = camera.Position.Add(camera.Right.Mul(velocity))
	}
}

// ------------------ MOUSE LOOK ------------------------

func (camera *Camera) ProcessMouseMovement(xOffset, yOffset float32, constrainPitch bool) {
	xOffset *= camera.MouseSensitivity
	yOffset *= camera.MouseSensitivity

	camera.Yaw += xOffset
	camera.Pitch += yOffset

	// Clamp pitch to prevent flipping
	if constrainPitch {
		if camera.Pitch > 89.0 {
			camera.Pitch = 89.0
		}
		if camera.Pitch < -89.0 {
			camera.Pitch = -89.0
		}
	}

	camera.updateCameraVectors()
}

// ------------------ ZOOM (SCROLL) ------------------------

func (camera *Camera) ProcessMouseScroll(yOffset float32) {
	camera.Zoom -= yOffset
	if camera.Zoom < 1.0 {
		camera.Zoom = 1.0
	}
	if camera.Zoom > 45.0 {
		camera.Zoom = 45.0
	}
}

// ------------------ VIEW MATRIX ------------------------

func (camera *Camera) GetViewMatrix() mgl32.Mat4 {
	return mgl32.LookAtV(
		camera.Position,
		camera.Position.Add(camera.Front),
		camera.Up,
	)
}

// ------------------ INTERNAL CALCULATION ------------------------

func (camera *Camera) updateCameraVectors() {
	yawRad := mgl32.DegToRad(camera.Yaw)
	pitchRad := mgl32.DegToRad(camera.Pitch)

	front := mgl32.Vec3{
		float32(math.Cos(float64(yawRad)) * math.Cos(float64(pitchRad))),
		float32(math.Sin(float64(pitchRad))),
		float32(math.Sin(float64(yawRad)) * math.Cos(float64(pitchRad))),
	}

	camera.Front = front.Normalize()
	camera.Right = camera.Front.Cross(camera.WorldUp).Normalize()
	camera.Up = camera.Right.Cross(camera.Front).Normalize()
}
