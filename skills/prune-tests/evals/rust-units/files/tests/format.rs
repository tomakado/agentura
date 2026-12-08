use units::format_bytes;

#[test]
fn test_format_kib() {
    assert_eq!(format_bytes(1536), "1.5 KiB");
}

#[test]
fn test_format_kib_2() {
    assert_eq!(format_bytes(2048), "2.0 KiB");
}

#[test]
fn test_format_mib() {
    assert_eq!(format_bytes(5 * 1024 * 1024), "5.0 MiB");
}
