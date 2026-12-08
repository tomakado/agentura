use std::time::Duration;
use units::parse_duration;

fn secs(n: u64) -> Duration {
    Duration::from_secs(n)
}

#[test]
fn test_parse_minutes() {
    assert_eq!(parse_duration("15m").unwrap(), secs(900));
}

#[test]
fn test_parse_mixed() {
    assert_eq!(parse_duration("1h30m").unwrap(), secs(5400));
}

#[test]
fn test_parse_seconds() {
    assert_eq!(parse_duration("45s").unwrap(), secs(45));
}
