package main

import (
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(1920, 1080, "intersticia")
	defer rl.CloseWindow()

	rl.SetLineWidth(5)
	camera := rl.NewCamera3D(rl.NewVector3(0, 2, 4), rl.NewVector3(0, 2, 0), rl.NewVector3(0, 1, 0), 60, rl.CameraPerspective)
	mapSize := 50
	playerPos := rl.NewVector3(0, 0.25, 0)
	//moveSpeed := float32(0.03)
	//cameraMovement := rl.NewVector3(0, 0, 0)
	//cameraRotation := rl.NewVector3(0, 0, 0)

	/*cameraRotation.X = rl.GetMousePosition().X
	cameraRotation.Y = 0.0
	cameraRotation.Z = 0.0*/ //rl.GetMousePosition().Y

	/*camera.Position.X = playerPos.X
	camera.Position.Z = playerPos.Z + 1
	camera.Position.Y = playerPos.Y + 0.5*/

	gravity := float32(-12.0)
	jumpForce := float32(5.0)
	groundLevel := float32(0.25)
	playerVelocity := rl.NewVector3(0, 0, 0)
	isGrounded := true

	rl.SetTargetFPS(60)
	rl.DisableCursor()

	for !rl.WindowShouldClose() {
		/*camera.Position.X = playerPos.X
		camera.Position.Z = playerPos.Z + 1
		camera.Position.Y = playerPos.Y + 0.5*/

		/*mouseDelta := rl.GetMouseDelta()
		cameraRotation.X = mouseDelta.X * 0.25
		cameraRotation.Y = mouseDelta.Y * 0.25
		cameraRotation.Z = 0.0*/

		/*cameraMovement.Z = 0.0
		cameraMovement.X = 0.0
		cameraMovement.Y = 0.0*/

		camera.Target = playerPos

		forward := rl.Vector3Subtract(playerPos, camera.Position)

		forward.Y = 0
		forward = rl.Vector3Normalize(forward)

		//worldUp := rl.NewVector3(0.0, 1.0, 0.0)
		//strafe := rl.Vector3CrossProduct(forward, worldUp)
		//strafe = rl.Vector3Normalize(strafe)

		deltaTime := rl.GetFrameTime()
		//distance := moveSpeed * dt

		if rl.IsKeyPressed(rl.KeySpace) && isGrounded {
			playerVelocity.Y = jumpForce
			isGrounded = false
		}

		if !isGrounded {
			playerVelocity.Y += gravity * deltaTime
		} else {
			playerVelocity.Y = 0
		}

		playerPos.Y += playerVelocity.Y * deltaTime

		if playerPos.Y <= groundLevel {
			playerPos.Y = groundLevel
			isGrounded = true
		}

		if rl.IsKeyPressed(rl.KeyLeftShift) {
			playerPos = rl.Vector3Add(playerPos, rl.Vector3Scale(forward, 5))
			camera.Position = rl.Vector3Add(camera.Position, rl.Vector3Scale(forward, 5))
			camera.Target = playerPos
		}

		if rl.IsKeyDown(rl.KeyW) {
			//cameraMovement.X = moveSpeed
			//playerPos = rl.Vector3Add(playerPos, rl.Vector3Scale(forward, distance))
			//camera.Position = rl.Vector3Add(camera.Position, rl.Vector3Scale(forward, distance))
			//camera.Target = rl.Vector3Add(camera.Target, rl.Vector3Scale(forward, distance))
			//playerPos.Z -= moveSpeed
			//camera.Position.Z -= moveSpeed
		}
		if rl.IsKeyDown(rl.KeyS) {
			//cameraMovement.X = -moveSpeed
			//playerPos = rl.Vector3Subtract(playerPos, rl.Vector3Scale(forward, distance))
			//camera.Position = rl.Vector3Subtract(camera.Position, rl.Vector3Scale(forward, distance))
			//camera.Target = rl.Vector3Subtract(camera.Target, rl.Vector3Scale(forward, distance))
		}
		if rl.IsKeyDown(rl.KeyD) {
			//cameraMovement.Z = moveSpeed
			//playerPos = rl.Vector3Add(playerPos, rl.Vector3Scale(strafe, distance))
			//camera.Position = rl.Vector3Add(camera.Position, rl.Vector3Scale(strafe, distance))
			//camera.Target = rl.Vector3Add(camera.Target, rl.Vector3Scale(strafe, distance))
		}
		if rl.IsKeyDown(rl.KeyA) {
			//cameraMovement.Z = -moveSpeed
			//playerPos = rl.Vector3Subtract(playerPos, rl.Vector3Scale(strafe, distance))
			//camera.Position = rl.Vector3Subtract(camera.Position, rl.Vector3Scale(strafe, distance))
			//camera.Target = rl.Vector3Subtract(camera.Target, rl.Vector3Scale(strafe, distance))
		}

		//playerPos = rl.Vector3Add(playerPos, cameraMovement)
		camera.Target = playerPos

		rl.UpdateCamera(&camera, rl.CameraThirdPerson)
		//rl.UpdateCameraPro(&camera, cameraMovement, cameraRotation, 0.0)
		//camera.Up.X = cameraRotation.X
		//camera.Up.Y = cameraRotation.Y
		//camera.Up.Z = cameraRotation.Z
		//rl.CameraYaw(&camera, cameraRotation.X, 255)
		//rl.CameraPitch(&camera, cameraRotation.Z, 0, 255, 255)

		//camera.Target = playerPos

		playerPos = camera.Target
		camera.Up.Y = 1
		camera.Up.X = 0
		camera.Up.Z = 0

		rl.BeginDrawing()

		rl.ClearBackground(rl.RayWhite)
		rl.BeginMode3D(camera)
		rl.DrawGrid(int32(mapSize*10), 0.6)
		rl.DrawPlane(rl.NewVector3(0, -0.01, 0), rl.NewVector2(float32(mapSize*2), float32(mapSize*2)), rl.White)

		rl.DrawCapsule(playerPos, rl.NewVector3(playerPos.X, playerPos.Y+0.7, playerPos.Z), 0.25, 1, 1, rl.Violet)
		rl.DrawCapsuleWires(playerPos, rl.NewVector3(playerPos.X, playerPos.Y+0.25, playerPos.Z), 0.1, 1, 1, rl.DarkPurple)

		rl.EndMode3D()

		rl.DrawText("intersticia (100% real)", 190, 200, 20, rl.Violet)
		rl.DrawText(strconv.FormatFloat(float64(playerVelocity.Y), 'f', -1, 64), 1600, 600, 20, rl.Violet)

		rl.EndDrawing()
	}
}
