module github.com/rasonyang/voip-denoise/measure

go 1.26

require (
	github.com/VoiceBlender/rnnoise-go v0.4.0
	github.com/rasonyang/voip-denoise v0.0.0-00010101000000-000000000000
)

require golang.org/x/sys v0.43.0 // indirect

replace github.com/rasonyang/voip-denoise => ../
