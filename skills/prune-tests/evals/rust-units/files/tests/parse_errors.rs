use units::{parse_duration, ParseError};

#[test]
fn test_empty() {
    let r = parse_duration("");
    assert!(r.is_err());
    assert_eq!(r.unwrap_err(), ParseError::Empty);
}

#[test]
fn test_bad_unit() {
    assert_eq!(parse_duration("5d"), Err(ParseError::BadUnit('d')));
}

#[test]
fn test_trailing_number() {
    assert!(parse_duration("5").is_err());
}
