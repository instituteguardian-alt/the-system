//! dng_oracle — the safe DNG/TIFF parser, exposed as a library and a CLI.
//!
//! This is the reference implementation your team wrote, in Rust, with a
//! stable JSON output. It is the *oracle* in the differential harness: given
//! a DNG buffer, it reports the canonical interpretation, which the differ
//! compares against the target binary's interpretation.
//!
//! Design choices, all deliberate:
//!   - Every arithmetic operation that could overflow is done in u64/i128 and
//!     checked before narrowing. This is the behavior the oracle asserts.
//!   - Every offset is validated against the buffer length before dereference.
//!   - Opcode streams are framed strictly: opcode_count, then per-opcode
//!     header (16 bytes), then param_len bytes. A stream that does not fit is
//!     rejected with a specific error.
//!   - The output includes the *rejection reason* when the oracle rejects, so
//!     the differ can distinguish "target accepted what oracle rejected"
//!     (bounds-check gap) from "target rejected what oracle accepted"
//!     (compatibility divergence, less interesting).

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Eq)]
pub enum Endian {
    Little,
    Big,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct IfdEntry {
    pub tag: u16,
    pub type_code: u16,
    pub count: u32,
    pub value_or_offset: u32,
    pub resolved: Resolved,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(tag = "kind")]
pub enum Resolved {
    Inline { bytes: Vec<u8> },
    OutOfLine { offset: u32, bytes: u32 },
    Unresolved { reason: String },
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Opcode {
    pub index: u32,
    pub opcode_id: u32,
    pub dng_version: u32,
    pub flags: u32,
    pub param_len: u32,
    pub params_offset: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OpcodeStream {
    pub tag: u16,
    pub declared_count: u32,
    pub parsed_count: u32,
    pub opcodes: Vec<Opcode>,
    pub error: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Ifd {
    pub offset: u32,
    pub entry_count: u16,
    pub entries: Vec<IfdEntry>,
    pub next_ifd: u32,
    pub error: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Dimensions {
    pub width: Option<u32>,
    pub height: Option<u32>,
    pub rows_per_strip: Option<u32>,
    pub tile_width: Option<u32>,
    pub tile_length: Option<u32>,
    pub strip_count: Option<u64>,
    pub tile_count_x: Option<u64>,
    pub tile_count_y: Option<u64>,
    pub tile_total: Option<u64>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OracleReport {
    pub endian: Option<Endian>,
    pub magic_ok: bool,
    pub first_ifd_offset: u32,
    pub ifd: Option<Ifd>,
    pub opcode_streams: Vec<OpcodeStream>,
    pub dimensions: Dimensions,
    pub accepted: bool,
    pub rejection_reason: Option<String>,
    pub buffer_len: u32,
}

const TAG_IMAGE_WIDTH: u16 = 0x0100;
const TAG_IMAGE_LENGTH: u16 = 0x0101;
const TAG_STRIP_OFFSETS: u16 = 0x0111;
const TAG_ROWS_PER_STRIP: u16 = 0x0116;
const TAG_STRIP_BYTE_COUNTS: u16 = 0x0117;
const TAG_TILE_WIDTH: u16 = 0x0142;
const TAG_TILE_LENGTH: u16 = 0x0143;
const TAG_TILE_OFFSETS: u16 = 0x0144;
const TAG_TILE_BYTE_COUNTS: u16 = 0x0145;
const TAG_OPCODE_LIST_1: u16 = 0xC740;
const TAG_OPCODE_LIST_2: u16 = 0xC741;
const TAG_OPCODE_LIST_3: u16 = 0xC7E1;

fn type_width(t: u16) -> Option<u32> {
    Some(match t {
        1 | 2 | 6 | 7 => 1,
        3 | 8 => 2,
        4 | 9 | 11 => 4,
        5 | 10 | 12 => 8,
        _ => return None,
    })
}

fn rd_u16(buf: &[u8], off: usize, be: bool) -> Option<u16> {
    if off + 2 > buf.len() {
        return None;
    }
    let (a, b) = (buf[off], buf[off + 1]);
    Some(if be { ((a as u16) << 8) | b as u16 } else { ((b as u16) << 8) | a as u16 })
}

fn rd_u32(buf: &[u8], off: usize, be: bool) -> Option<u32> {
    if off + 4 > buf.len() {
        return None;
    }
    let b = &buf[off..off + 4];
    Some(if be {
        ((b[0] as u32) << 24) | ((b[1] as u32) << 16) | ((b[2] as u32) << 8) | b[3] as u32
    } else {
        ((b[3] as u32) << 24) | ((b[2] as u32) << 16) | ((b[1] as u32) << 8) | b[0] as u32
    })
}

fn rd_be32(buf: &[u8], off: usize) -> Option<u32> {
    if off + 4 > buf.len() {
        return None;
    }
    let b = &buf[off..off + 4];
    Some(((b[0] as u32) << 24) | ((b[1] as u32) << 16) | ((b[2] as u32) << 8) | b[3] as u32)
}

fn has_range(total: usize, off: usize, span: usize) -> bool {
    off <= total && span <= total - off
}

/// Parse the DNG buffer and produce the canonical report. Never panics on
/// any input; all errors are reported in the returned struct.
pub fn parse(buf: &[u8]) -> OracleReport {
    let mut report = OracleReport {
        endian: None,
        magic_ok: false,
        first_ifd_offset: 0,
        ifd: None,
        opcode_streams: Vec::new(),
        dimensions: Dimensions {
            width: None,
            height: None,
            rows_per_strip: None,
            tile_width: None,
            tile_length: None,
            strip_count: None,
            tile_count_x: None,
            tile_count_y: None,
            tile_total: None,
        },
        accepted: false,
        rejection_reason: None,
        buffer_len: buf.len() as u32,
    };

    if buf.len() < 8 {
        report.rejection_reason = Some("buffer shorter than 8-byte TIFF header".into());
        return report;
    }

    let be = match (buf[0], buf[1]) {
        (b'I', b'I') => false,
        (b'M', b'M') => true,
        _ => {
            report.rejection_reason = Some("bad byte-order marker".into());
            return report;
        }
    };
    report.endian = Some(if be { Endian::Big } else { Endian::Little });

    let magic = rd_u16(buf, 2, be).unwrap_or(0);
    if magic != 42 {
        report.rejection_reason = Some(format!("bad magic {magic}"));
        return report;
    }
    report.magic_ok = true;

    let ifd0 = rd_u32(buf, 4, be).unwrap_or(0);
    report.first_ifd_offset = ifd0;

    let ifd = match parse_ifd(buf, ifd0, be, &mut report.opcode_streams, &mut report.dimensions) {
        Ok(i) => i,
        Err(e) => {
            report.rejection_reason = Some(e);
            return report;
        }
    };
    report.ifd = Some(ifd);
    report.accepted = true;
    report
}

fn parse_ifd(
    buf: &[u8],
    off: u32,
    be: bool,
    streams: &mut Vec<OpcodeStream>,
    dims: &mut Dimensions,
) -> Result<Ifd, String> {
    let off = off as usize;
    if !has_range(buf.len(), off, 2) {
        return Err(format!("IFD offset 0x{off:x} out of range"));
    }
    let count = rd_u16(buf, off, be).ok_or_else(|| "short IFD count".to_string())?;
    let entries_start = off + 2;
    let entries_bytes = (count as usize).checked_mul(12).ok_or_else(|| "entry count overflow".to_string())?;
    let next_off_pos = entries_start.checked_add(entries_bytes).ok_or_else(|| "entries end overflow".to_string())?;
    if !has_range(buf.len(), entries_start, entries_bytes) {
        return Err(format!("IFD at 0x{off:x}: entries truncated"));
    }
    if !has_range(buf.len(), next_off_pos, 4) {
        return Err(format!("IFD at 0x{off:x}: missing next-IFD offset"));
    }

    let mut entries = Vec::with_capacity(count as usize);
    for i in 0..count {
        let ep = entries_start + (i as usize) * 12;
        let tag = rd_u16(buf, ep, be).unwrap_or(0);
        let type_code = rd_u16(buf, ep + 2, be).unwrap_or(0);
        let cnt = rd_u32(buf, ep + 4, be).unwrap_or(0);
        let vo = rd_u32(buf, ep + 8, be).unwrap_or(0);

        let resolved = resolve_entry(buf, type_code, cnt, vo, be);
        let entry = IfdEntry { tag, type_code, count: cnt, value_or_offset: vo, resolved: resolved.clone() };

        // Dimension tags: only accept scalar SHORT/LONG.
        if let Resolved::Inline { bytes } = &resolved {
            if let Some(v) = scalar_u32(bytes, type_code, be) {
                match tag {
                    TAG_IMAGE_WIDTH => dims.width = Some(v),
                    TAG_IMAGE_LENGTH => dims.height = Some(v),
                    TAG_ROWS_PER_STRIP => dims.rows_per_strip = Some(v),
                    TAG_TILE_WIDTH => dims.tile_width = Some(v),
                    TAG_TILE_LENGTH => dims.tile_length = Some(v),
                    _ => {}
                }
            }
        }

        // Opcode tags: parse the byte stream.
        if tag == TAG_OPCODE_LIST_1 || tag == TAG_OPCODE_LIST_2 || tag == TAG_OPCODE_LIST_3 {
            let (bytes, offset) = match &resolved {
                Resolved::Inline { bytes } => (bytes.clone(), None),
                Resolved::OutOfLine { offset, bytes: n } => {
                    let s = *offset as usize;
                    let n = *n as usize;
                    if !has_range(buf.len(), s, n) {
                        streams.push(OpcodeStream {
                            tag, declared_count: 0, parsed_count: 0, opcodes: vec![],
                            error: Some(format!("opcode tag 0x{tag:04x}: payload out of range")),
                        });
                        entries.push(entry);
                        continue;
                    }
                    (buf[s..s + n].to_vec(), Some(*offset))
                }
                Resolved::Unresolved { reason } => {
                    streams.push(OpcodeStream {
                        tag, declared_count: 0, parsed_count: 0, opcodes: vec![],
                        error: Some(format!("opcode tag 0x{tag:04x}: {reason}")),
                    });
                    entries.push(entry);
                    continue;
                }
            };
            streams.push(parse_opcode_stream(tag, &bytes, offset));
        }

        entries.push(entry);
    }

    let next_ifd = rd_u32(buf, next_off_pos, be).unwrap_or(0);

    // Compute strip/tile counts.
    if let (Some(h), Some(rps)) = (dims.height, dims.rows_per_strip) {
        if rps > 0 {
            dims.strip_count = Some(((h as u64) + (rps as u64) - 1) / (rps as u64));
        }
    }
    if let (Some(w), Some(h), Some(tw), Some(th)) = (dims.width, dims.height, dims.tile_width, dims.tile_length) {
        if tw > 0 && th > 0 {
            let tx = ((w as u64) + (tw as u64) - 1) / (tw as u64);
            let ty = ((h as u64) + (th as u64) - 1) / (th as u64);
            dims.tile_count_x = Some(tx);
            dims.tile_count_y = Some(ty);
            dims.tile_total = tx.checked_mul(ty);
        }
    }

    Ok(Ifd { offset: off as u32, entry_count: count, entries, next_ifd, error: None })
}

fn resolve_entry(buf: &[u8], type_code: u16, count: u32, vo: u32, be: bool) -> Resolved {
    let w = match type_width(type_code) {
        Some(w) => w,
        None => return Resolved::Unresolved { reason: format!("unknown type {type_code}") },
    };
    let total64 = (count as u64) * (w as u64);
    if total64 > u32::MAX as u64 {
        return Resolved::Unresolved { reason: format!("count*width {total64} overflows") };
    }
    let total = total64 as u32;
    if total <= 4 {
        let bytes = if be {
            vec![(vo >> 24) as u8, (vo >> 16) as u8, (vo >> 8) as u8, vo as u8]
        } else {
            vec![vo as u8, (vo >> 8) as u8, (vo >> 16) as u8, (vo >> 24) as u8]
        };
        return Resolved::Inline { bytes };
    }
    let off = vo as usize;
    if !has_range(buf.len(), off, total as usize) {
        return Resolved::Unresolved { reason: format!("offset 0x{off:x} + {total} out of range") };
    }
    Resolved::OutOfLine { offset: vo, bytes: total }
}

fn scalar_u32(bytes: &[u8], type_code: u16, be: bool) -> Option<u32> {
    match type_code {
        3 => {
            if bytes.len() < 2 { return None; }
            let v = if be {
                ((bytes[0] as u16) << 8) | bytes[1] as u16
            } else {
                ((bytes[1] as u16) << 8) | bytes[0] as u16
            };
            Some(v as u32)
        }
        4 => {
            if bytes.len() < 4 { return None; }
            Some(if be {
                ((bytes[0] as u32) << 24) | ((bytes[1] as u32) << 16) | ((bytes[2] as u32) << 8) | bytes[3] as u32
            } else {
                ((bytes[3] as u32) << 24) | ((bytes[2] as u32) << 16) | ((bytes[1] as u32) << 8) | bytes[0] as u32
            })
        }
        _ => None,
    }
}

fn parse_opcode_stream(tag: u16, bytes: &[u8], base_offset: Option<u32>) -> OpcodeStream {
    let mut stream = OpcodeStream {
        tag,
        declared_count: 0,
        parsed_count: 0,
        opcodes: vec![],
        error: None,
    };
    if bytes.len() < 4 {
        stream.error = Some(format!("opcode tag 0x{tag:04x}: fewer than 4 bytes"));
        return stream;
    }
    let count = rd_be32(bytes, 0).unwrap_or(0);
    stream.declared_count = count;
    let mut cursor = 4usize;
    for i in 0..count {
        if !has_range(bytes.len(), cursor, 16) {
            stream.error = Some(format!("opcode {i}: truncated header"));
            return stream;
        }
        let opcode_id = rd_be32(bytes, cursor).unwrap_or(0);
        let dng_version = rd_be32(bytes, cursor + 4).unwrap_or(0);
        let flags = rd_be32(bytes, cursor + 8).unwrap_or(0);
        let param_len = rd_be32(bytes, cursor + 12).unwrap_or(0);
        cursor += 16;
        if !has_range(bytes.len(), cursor, param_len as usize) {
            stream.error = Some(format!(
                "opcode {i} (id=0x{opcode_id:08x}): param_len {param_len} exceeds remaining {}",
                bytes.len() - cursor
            ));
            return stream;
        }
        stream.opcodes.push(Opcode {
            index: i,
            opcode_id,
            dng_version,
            flags,
            param_len,
            params_offset: base_offset.unwrap_or(0) + cursor as u32,
        });
        cursor += param_len as usize;
        stream.parsed_count += 1;
    }
    stream
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sample() -> Vec<u8> {
        let mut b = vec![0u8; 72];
        b[0] = b'I'; b[1] = b'I';
        b[2] = 42; b[3] = 0;
        b[4] = 8;
        b[8] = 3;
        // Entry 0: ImageWidth SHORT 1 128
        b[10] = 0x00; b[11] = 0x01; b[12] = 0x03; b[13] = 0x00;
        b[14] = 1; b[18] = 128;
        // Entry 1: ImageLength SHORT 1 64
        b[22] = 0x01; b[23] = 0x01; b[24] = 0x03; b[25] = 0x00;
        b[26] = 1; b[30] = 64;
        // Entry 2: OpcodeList1 UNDEFINED 24 offset 48
        b[34] = 0x40; b[35] = 0xC7; b[36] = 0x07; b[37] = 0x00;
        b[38] = 24; b[42] = 48;
        // Opcode payload at 48
        b[48..52].copy_from_slice(&1u32.to_be_bytes());
        b[52..56].copy_from_slice(&1u32.to_be_bytes());
        b[56..60].copy_from_slice(&0x0100_0000u32.to_be_bytes());
        b[60..64].copy_from_slice(&1u32.to_be_bytes());
        b[64..68].copy_from_slice(&4u32.to_be_bytes());
        b[68..72].copy_from_slice(&[0xAA, 0xBB, 0xCC, 0xDD]);
        b
    }

    #[test]
    fn parses_valid_sample() {
        let r = parse(&sample());
        assert!(r.accepted);
        assert_eq!(r.dimensions.width, Some(128));
        assert_eq!(r.dimensions.height, Some(64));
        assert_eq!(r.opcode_streams.len(), 1);
        assert_eq!(r.opcode_streams[0].parsed_count, 1);
        assert!(r.opcode_streams[0].error.is_none());
    }

    #[test]
    fn rejects_short_header() {
        let r = parse(&[0u8; 3]);
        assert!(!r.accepted);
        assert!(r.rejection_reason.is_some());
    }

    #[test]
    fn rejects_bad_magic() {
        let mut b = vec![0u8; 8];
        b[0] = b'I'; b[1] = b'I';
        let r = parse(&b);
        assert!(!r.accepted);
    }

    #[test]
    fn rejects_ifd_out_of_range() {
        let mut b = vec![0u8; 8];
        b[0] = b'I'; b[1] = b'I';
        b[2] = 42;
        b[4..8].copy_from_slice(&0xFFFFu32.to_le_bytes());
        let r = parse(&b);
        assert!(!r.accepted);
    }

    #[test]
    fn detects_opcode_param_len_overflow() {
        let mut b = sample();
        // Corrupt param_len to be huge.
        b[64..68].copy_from_slice(&0xFFFF_FFFFu32.to_be_bytes());
        let r = parse(&b);
        assert!(r.accepted); // IFD still parses
        assert_eq!(r.opcode_streams.len(), 1);
        assert!(r.opcode_streams[0].error.is_some());
    }
}
