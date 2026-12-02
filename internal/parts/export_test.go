// Test-only handles on the private part mints, so this package's external tests
// can build part-local fixtures. They exist only in the parts test binary.

package parts

var (
	FrameMint          = frameMint
	SteererMint        = steererMint
	LowerHeadsetMint   = lowerHeadsetMint
	ForkMint           = forkMint
	SeatTubeCollarMint = seatTubeCollarMint
	SeatpostMint       = seatpostMint
	SeatpostCradleMint = seatpostCradleMint
	StemMint           = stemMint
	HandlebarMint      = handlebarMint
)
