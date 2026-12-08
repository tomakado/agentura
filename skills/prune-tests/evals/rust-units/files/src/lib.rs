//! Parse durations like "1h30m" and format byte counts.

use std::fmt;
use std::time::Duration;

#[derive(Debug, PartialEq, Eq)]
pub enum ParseError {
    Empty,
    BadNumber(String),
    BadUnit(char),
}

impl fmt::Display for ParseError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            ParseError::Empty => write!(f, "empty duration"),
            ParseError::BadNumber(s) => write!(f, "bad number: {s}"),
            ParseError::BadUnit(c) => write!(f, "bad unit: {c}"),
        }
    }
}

impl std::error::Error for ParseError {}

/// Parse "2h", "15m", "1h30m", "45s". Units: h, m, s.
pub fn parse_duration(s: &str) -> Result<Duration, ParseError> {
    if s.is_empty() {
        return Err(ParseError::Empty);
    }
    let mut total = 0u64;
    let mut num = String::new();
    for c in s.chars() {
        if c.is_ascii_digit() {
            num.push(c);
            continue;
        }
        let n: u64 = num.parse().map_err(|_| ParseError::BadNumber(num.clone()))?;
        total += match c {
            'h' => n * 3600,
            'm' => n * 60,
            's' => n,
            other => return Err(ParseError::BadUnit(other)),
        };
        num.clear();
    }
    if !num.is_empty() {
        return Err(ParseError::BadNumber(num));
    }
    Ok(Duration::from_secs(total))
}

/// Format bytes using binary units with one decimal: 1536 -> "1.5 KiB". Below 1024 -> "N B".
pub fn format_bytes(n: u64) -> String {
    const UNITS: [&str; 4] = ["KiB", "MiB", "GiB", "TiB"];
    if n < 1024 {
        return format!("{n} B");
    }
    let mut v = n as f64 / 1024.0;
    let mut i = 0;
    while v >= 1024.0 && i < UNITS.len() - 1 {
        v /= 1024.0;
        i += 1;
    }
    format!("{v:.1} {}", UNITS[i])
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_format_bytes_old_rounding_bug_fixed() {
        // previously 1023 was printed as "1.0 KiB"; this was fixed
        assert_eq!(format_bytes(1023), "1023 B");
    }

    #[test]
    fn test_error_debug() {
        assert_eq!(format!("{:?}", ParseError::Empty), "Empty");
    }

    #[test]
    fn test_sanity() {
        assert_eq!(2 + 2, 4);
    }
}
