package oss

type SampleFormat uint32

/* From <sys/soundcard.h>. */
const (
	// SampleFormatQuery    = 0x00000000 /* Return current format */
	SampleFormatMuLaw    = 0x00000001 /* Logarithmic mu-law */
	SampleFormatALaw     = 0x00000002 /* Logarithmic A-law */
	SampleFormatIMAADPCM = 0x00000004 /* A 4:1 compressed format where 16-bit squence represented using the the average 4 bits per sample */
	SampleFormatU8       = 0x00000008 /* Unsigned 8-bit */
	SampleFormatS16LE    = 0x00000010 /* Little endian signed 16-bit */
	SampleFormatS16BE    = 0x00000020 /* Big endian signed 16-bit */
	SampleFormatS8       = 0x00000040 /* Signed 8-bit */
	SampleFormatU16LE    = 0x00000080 /* Little endian unsigned 16-bit */
	SampleFormatU16BE    = 0x00000100 /* Big endian unsigned 16-bit */
	SampleFormatMPEG     = 0x00000200 /* MPEG MP2/MP3 audio */
	SampleFormatAC3      = 0x00000400 /* Dolby Digital AC3 */

	/*
	 * 32-bit formats below used for 24-bit audio data where the data is stored
	 * in the 24 most significant bits and the least significant bits are not used
	 * (should be set to 0).
	 */
	SampleFormatS32LE = 0x00001000 /* Little endian signed 32-bit */
	SampleFormatS32BE = 0x00002000 /* Big endian signed 32-bit */
	SampleFormatU32LE = 0x00004000 /* Little endian unsigned 32-bit */
	SampleFormatU32BE = 0x00008000 /* Big endian unsigned 32-bit */
	SampleFormatS24LE = 0x00010000 /* Little endian signed 24-bit */
	SampleFormatS24BE = 0x00020000 /* Big endian signed 24-bit */
	SampleFormatU24LE = 0x00040000 /* Little endian unsigned 24-bit */
	SampleFormatU24BE = 0x00080000 /* Big endian unsigned 24-bit */
)
