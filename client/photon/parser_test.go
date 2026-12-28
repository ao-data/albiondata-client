package photon

import (
	"encoding/binary"
	"testing"
)

// buildFragmentPacket wraps a single SendFragment command into a minimal
// valid Photon UDP packet (12-byte header + 12-byte command header +
// 20-byte fragment header + data).
func buildFragmentPacket(startSeq, fragCount, fragNum, totalLen, fragOffset uint32, data []byte) []byte {
	hdr := []byte{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}

	fragHdr := make([]byte, fragmentHeaderLength)
	binary.BigEndian.PutUint32(fragHdr[0:], startSeq)
	binary.BigEndian.PutUint32(fragHdr[4:], fragCount)
	binary.BigEndian.PutUint32(fragHdr[8:], fragNum)
	binary.BigEndian.PutUint32(fragHdr[12:], totalLen)
	binary.BigEndian.PutUint32(fragHdr[16:], fragOffset)

	cmdData := append(fragHdr, data...)

	cmdHdr := make([]byte, commandHeaderLength)
	cmdHdr[0] = cmdSendFragment
	binary.BigEndian.PutUint32(cmdHdr[4:], uint32(commandHeaderLength+len(cmdData)))

	pkt := append(append([]byte{}, hdr...), cmdHdr...)
	pkt = append(pkt, cmdData...)
	return pkt
}

// TestPendingSegments_BoundedByCap verifies that incomplete fragment
// reassembly (e.g. because a fragment was lost to packet loss during a
// network hiccup) doesn't grow pendingSegments without bound - each
// abandoned start-of-fragment allocates a totalLen-sized buffer that is
// never released otherwise.
func TestPendingSegments_BoundedByCap(t *testing.T) {
	parser := NewPhotonParser(nil, nil, nil)

	for i := 0; i < maxPendingSegments*4; i++ {
		// Send only the first fragment of a 2-fragment message, so it never
		// completes and stays in pendingSegments.
		pkt := buildFragmentPacket(uint32(i), 2, 0, 20, 0, make([]byte, 10))
		parser.ReceivePacket(pkt)
	}

	if len(parser.pendingSegments) > maxPendingSegments {
		t.Fatalf("pendingSegments grew to %d entries, want capped at %d", len(parser.pendingSegments), maxPendingSegments)
	}
}

// TestPendingSegments_RejectsOversizedTotalLength verifies a corrupt or
// hostile totalLen field (read straight off the wire) can't force a huge
// allocation.
func TestPendingSegments_RejectsOversizedTotalLength(t *testing.T) {
	parser := NewPhotonParser(nil, nil, nil)

	pkt := buildFragmentPacket(1, 2, 0, maxSegmentTotalLength+1, 0, make([]byte, 10))
	parser.ReceivePacket(pkt)

	if len(parser.pendingSegments) != 0 {
		t.Fatalf("pendingSegments has %d entries, want 0 for an oversized totalLen", len(parser.pendingSegments))
	}
}

// TestStringArrayResponse_KeepsParameterTable verifies that a response
// carrying a string array where the debug message would normally be still
// surfaces the parameter table after it. That table holds the real
// operation code (253), which is the only way the listener can tell market
// orders apart from other responses of the same shape.
func TestStringArrayResponse_KeepsParameterTable(t *testing.T) {
	msg := []byte{
		1,    // Photon opCode
		0, 0, // return code
		typeArray | typeString, 2, // string array with 2 entries
		2, '{', '}',
		4, 'B', 'x', 'y', 'z',
		1,                     // parameter table with 1 entry
		253, typeShort, 89, 0, // 253 = 89, little-endian
	}

	cmdHdr := make([]byte, commandHeaderLength)
	cmdHdr[0] = cmdSendReliable
	binary.BigEndian.PutUint32(cmdHdr[4:], uint32(commandHeaderLength+2+len(msg)))

	pkt := []byte{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}
	pkt = append(pkt, cmdHdr...)
	pkt = append(pkt, 0, MsgResponse) // signal byte, message type
	pkt = append(pkt, msg...)

	var got map[byte]interface{}
	parser := NewPhotonParser(nil, func(_ byte, _ int16, _ string, params map[byte]interface{}) {
		got = params
	}, nil)
	parser.ReceivePacket(pkt)

	if got == nil {
		t.Fatal("OnResponse was not called")
	}
	arr, ok := got[0].([]string)
	if !ok || len(arr) != 2 || arr[0] != "{}" || arr[1] != "Bxyz" {
		t.Errorf("params[0] = %#v, want the string array", got[0])
	}
	if code, ok := got[253].(int16); !ok || code != 89 {
		t.Errorf("params[253] = %#v, want int16(89)", got[253])
	}
}
