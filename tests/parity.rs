//! Behavior shared with the Go releases that preceded this implementation.

use dashlane_to_bitwarden::{SourceStatus, convert, convert_to_file};
use std::{
    fs,
    path::Path,
    process::{Command, Output},
};

fn run(dir: &Path, agent: &str, args: &[&str]) -> Output {
    Command::new(env!("CARGO_BIN_EXE_dashlane-to-bitwarden"))
        .current_dir(dir)
        .env("AGENT", agent)
        .args(args)
        .output()
        .unwrap()
}

fn source(dir: &Path) {
    fs::create_dir(dir.join("source")).unwrap();
    fs::write(
        dir.join("source/credentials.csv"),
        "title,password\nExample,synthetic\n",
    )
    .unwrap();
    fs::write(dir.join("source/payments.csv"), "type,name\n").unwrap();
    fs::write(dir.join("source/ids.csv"), "").unwrap();
}

#[test]
fn summaries_report_which_categories_were_loaded_and_skipped() {
    let dir = tempfile::tempdir().unwrap();
    source(dir.path());
    let human = run(dir.path(), "0", &["source", "out.json"]);
    assert!(human.status.success());
    assert_eq!(
        String::from_utf8(human.stdout).unwrap(),
        "Source: source\n  Loaded credentials.csv (1 rows)\n  Loaded payments.csv (0 rows)\n  Skipped personalInfo.csv (not found)\n  Skipped ids.csv (empty)\n  Skipped securenotes.csv (not found)\nCreated: out.json\nLogins: 1\nCards: 0\nIdentities: 0\nSecure Notes: 0\n"
    );
    let agent = run(dir.path(), "1", &["source", "out.json"]);
    let summary: serde_json::Value = serde_json::from_slice(&agent.stdout).unwrap();
    assert_eq!(
        summary,
        serde_json::json!({"output": "out.json", "items": 1, "logins": 1, "cards": 0, "identities": 0, "secure_notes": 0, "skipped": ["personalInfo.csv", "ids.csv", "securenotes.csv"]})
    );
    let export = convert(&dir.path().join("source")).unwrap();
    assert_eq!(export.sources[0].status, SourceStatus::Loaded(1));
    assert_eq!(export.sources[3].file, "ids.csv");
    let json = serde_json::to_value(&export).unwrap();
    assert_eq!(json.as_object().unwrap().len(), 3);
}

#[test]
fn every_version_spelling_prints_the_raw_version() {
    let dir = tempfile::tempdir().unwrap();
    for flag in ["--version", "-version", "-v"] {
        let output = run(dir.path(), "0", &[flag]);
        assert_eq!(output.status.code(), Some(0), "{flag}");
        assert_eq!(output.stdout, b"1.1.0\n");
    }
    fs::create_dir(dir.path().join("in")).unwrap();
    let output = run(dir.path(), "0", &["in", "-version"]);
    assert_eq!(output.status.code(), Some(2));
}

#[test]
fn item_fields_keep_the_published_order() {
    let dir = tempfile::tempdir().unwrap();
    source(dir.path());
    let output = dir.path().join("out.json");
    convert_to_file(&dir.path().join("source"), &output).unwrap();
    let text = fs::read_to_string(output).unwrap();
    let item = &text[text.find("\"items\"").unwrap()..];
    let positions = [
        "\"id\"",
        "\"organizationId\"",
        "\"folderId\"",
        "\"type\"",
        "\"name\"",
        "\"notes\"",
        "\"favorite\"",
        "\"login\"",
        "\"reprompt\"",
    ]
    .map(|key| item.find(key).unwrap());
    assert!(positions.is_sorted(), "{positions:?}");
}

#[test]
fn a_truncated_export_fails_instead_of_losing_rows() {
    let dir = tempfile::tempdir().unwrap();
    let csv = dir.path().join("securenotes.csv");
    for text in ["title,note\nFirst,kept\nSecond,\"cut off", "title,\"note"] {
        fs::write(&csv, text).unwrap();
        let error = convert(dir.path()).err().unwrap().to_string();
        assert_eq!(error, "securenotes.csv ends inside a quoted field");
    }
    fs::write(&csv, "title,note\nFirst,\"complete\"").unwrap();
    assert_eq!(convert(dir.path()).unwrap().items.len(), 1);
    fs::write(&csv, "title,note\nFirst,one,two\n").unwrap();
    assert_eq!(
        convert(dir.path()).err().unwrap().to_string(),
        "securenotes.csv record 1 has 3 fields; expected 2"
    );
}

#[test]
fn an_unwritable_output_location_is_an_error() {
    let dir = tempfile::tempdir().unwrap();
    source(dir.path());
    let error = convert_to_file(&dir.path().join("source"), dir.path())
        .err()
        .unwrap();
    assert!(error.to_string().ends_with("is a directory"));
}

#[cfg(unix)]
#[test]
fn symlinked_and_stream_outputs_receive_the_export() {
    let dir = tempfile::tempdir().unwrap();
    source(dir.path());
    let real = dir.path().join("real.json");
    fs::write(&real, "old").unwrap();
    let link = dir.path().join("link.json");
    std::os::unix::fs::symlink("real.json", &link).unwrap();
    convert_to_file(&dir.path().join("source"), &link).unwrap();
    assert!(link.symlink_metadata().unwrap().is_symlink());
    assert!(
        fs::read_to_string(&real)
            .unwrap()
            .contains("\"encrypted\": false")
    );

    let output = run(dir.path(), "1", &["source", "/dev/stdout"]);
    assert!(
        output.status.success(),
        "{}",
        String::from_utf8_lossy(&output.stderr)
    );
    let mut values =
        serde_json::Deserializer::from_slice(&output.stdout).into_iter::<serde_json::Value>();
    let export = values.next().unwrap().unwrap();
    assert_eq!(export["items"][0]["login"]["password"], "synthetic");
    assert_eq!(values.next().unwrap().unwrap()["logins"], 1);
    convert_to_file(&dir.path().join("source"), Path::new("/dev/null")).unwrap();
}

#[cfg(unix)]
#[test]
fn unreadable_categories_and_unopenable_outputs_are_errors() {
    let dir = tempfile::tempdir().unwrap();
    source(dir.path());
    let socket = dir.path().join("socket");
    let _listener = std::os::unix::net::UnixListener::bind(&socket).unwrap();
    let input = dir.path().join("source");
    let error = convert_to_file(&input, &socket).err().unwrap().to_string();
    assert!(error.starts_with("open output "), "{error}");
    std::os::unix::fs::symlink("securenotes.csv", input.join("securenotes.csv")).unwrap();
    let error = convert(&input).err().unwrap().to_string();
    assert_eq!(error, "open securenotes.csv");
}
