use std::time::Duration;
use units::parse_duration;

fn secs(n: u64) -> Duration {
    Duration::from_secs(n)
}

#[test]
fn test_parse_hours() {
    assert_eq!(parse_duration("2h").unwrap(), secs(7200));
}

#[test]
fn test_parse_one_hour() {
    assert_eq!(parse_duration("1h").unwrap(), secs(3600));
}
