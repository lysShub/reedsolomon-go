//go:build amd64
// +build amd64

package galois

import (
	"simd/archsimd"
	"unsafe"

	"golang.org/x/sys/cpu"
)

var (
	useGFNI = cpu.X86.HasAVX512GFNI
	useSSE2 = cpu.X86.HasSSE2
)

func mulVect(c byte, i, o []byte) {
	if useGFNI {
		mulVect_gfni(c, i, o)
	} else if useSSE2 {
		mulVect_simd(c, i, o)
	} else {
		mulVect_go(c, i, o)
	}
}
func mulXorVect(c byte, i, o []byte) {
	if useGFNI {
		mulXorVect_gfni(c, i, o)
	} else if useSSE2 {
		mulXorVect_simd(c, i, o)
	} else {
		mulXorVect_go(c, i, o)
	}
}
func xorVect(i, o []byte) {
	if useGFNI || useSSE2 {
		xorVect_simd(i, o)
	} else {
		xorVect_go(i, o)
	}
}
func lastIndex(s []byte, v byte) int {
	if useGFNI || useSSE2 {
		return lastIndex_simd(s, v)
	}
	return lastIndex_go(s, v)
}

func maskToBits(m archsimd.Mask8x16) uint16 { return m.ToBits() }
func maskNonZero(m archsimd.Mask8x16) bool  { return m.ToBits() != 0 }
func lookupOrZero(t archsimd.Uint8x16, idx archsimd.Uint8x16) archsimd.Uint8x16 {
	return t.PermuteOrZero(idx.BitsToInt8())
}

func mulVect_gfni(c byte, i, o []byte) {
	n := len(i)
	switch c {
	case 0:
		clear(o[:n])
	case 1:
		copy(o[:n], i)
	default:
		iPtr := unsafe.Pointer(unsafe.SliceData(i))
		oPtr := unsafe.Pointer(unsafe.SliceData(o))

		cVec := archsimd.BroadcastUint8x64(c)
		for n >= 256 {
			v0 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(iPtr, 64*0)))
			v1 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(iPtr, 64*1)))
			v2 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(iPtr, 64*2)))
			v3 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(iPtr, 64*3)))

			v0.GaloisFieldMul(cVec).StoreArray((*[64]uint8)(unsafe.Add(oPtr, 64*0)))
			v1.GaloisFieldMul(cVec).StoreArray((*[64]uint8)(unsafe.Add(oPtr, 64*1)))
			v2.GaloisFieldMul(cVec).StoreArray((*[64]uint8)(unsafe.Add(oPtr, 64*2)))
			v3.GaloisFieldMul(cVec).StoreArray((*[64]uint8)(unsafe.Add(oPtr, 64*3)))

			iPtr = unsafe.Add(iPtr, 256)
			oPtr = unsafe.Add(oPtr, 256)
			n -= 256
		}

		for n >= 64 {
			v0 := archsimd.LoadUint8x64Array((*[64]uint8)(iPtr))
			v0.GaloisFieldMul(cVec).StoreArray((*[64]uint8)(oPtr))

			iPtr = unsafe.Add(iPtr, 64)
			oPtr = unsafe.Add(oPtr, 64)
			n -= 64
		}

		tailI := unsafe.Slice((*uint8)(iPtr), n)
		tailO := unsafe.Slice((*uint8)(oPtr), n)
		t := mulTable[c]
		for k := range tailI {
			tailO[k] = t[tailI[k]]
		}
	}
}

func mulXorVect_gfni(c byte, i, o []byte) {
	n := len(i)
	switch c {
	case 0:
	case 1:
		xorVect_simd(i, o)
	default:
		iPtr := unsafe.Pointer(unsafe.SliceData(i))
		oPtr := unsafe.Pointer(unsafe.SliceData(o))

		cVec := archsimd.BroadcastUint8x64(c)
		for n >= 256 {
			v0 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(iPtr, 64*0)))
			v1 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(iPtr, 64*1)))
			v2 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(iPtr, 64*2)))
			v3 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(iPtr, 64*3)))

			e0 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(oPtr, 64*0)))
			e1 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(oPtr, 64*1)))
			e2 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(oPtr, 64*2)))
			e3 := archsimd.LoadUint8x64Array((*[64]uint8)(unsafe.Add(oPtr, 64*3)))

			v0.GaloisFieldMul(cVec).Xor(e0).StoreArray((*[64]uint8)(unsafe.Add(oPtr, 64*0)))
			v1.GaloisFieldMul(cVec).Xor(e1).StoreArray((*[64]uint8)(unsafe.Add(oPtr, 64*1)))
			v2.GaloisFieldMul(cVec).Xor(e2).StoreArray((*[64]uint8)(unsafe.Add(oPtr, 64*2)))
			v3.GaloisFieldMul(cVec).Xor(e3).StoreArray((*[64]uint8)(unsafe.Add(oPtr, 64*3)))

			iPtr = unsafe.Add(iPtr, 256)
			oPtr = unsafe.Add(oPtr, 256)
			n -= 256
		}

		for n >= 64 {
			v0 := archsimd.LoadUint8x64Array((*[64]uint8)(iPtr))
			e0 := archsimd.LoadUint8x64Array((*[64]uint8)(oPtr))
			v0.GaloisFieldMul(cVec).Xor(e0).StoreArray((*[64]uint8)(oPtr))

			iPtr = unsafe.Add(iPtr, 64)
			oPtr = unsafe.Add(oPtr, 64)
			n -= 64
		}

		tailI := unsafe.Slice((*uint8)(iPtr), n)
		tailO := unsafe.Slice((*uint8)(oPtr), n)
		t := mulTable[c]
		for k := range tailI {
			tailO[k] ^= t[tailI[k]]
		}
	}
}
