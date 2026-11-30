use anyhow::{Context, Result, bail};
use std::{
    collections::{BTreeMap, BTreeSet},
    fs::File,
    io::Read,
    path::{Path, PathBuf},
};

pub const FILES: [&str; 5] = [
    "credentials.csv",
    "payments.csv",
    "personalInfo.csv",
    "ids.csv",
    "securenotes.csv",
];
pub type Row = BTreeMap<String, String>;

/// Appended to every CSV stream; an unterminated quoted field swallows it.
const END_MARKER: &str = "\0end of export\0";

/// What one recognized source file contributed.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum SourceStatus {
    Loaded(usize),
    Missing,
    Empty,
}

pub struct Source {
    pub file: &'static str,
    pub status: SourceStatus,
}

pub enum Input {
    Directory(PathBuf),
    Archive(Box<zip::ZipArchive<File>>),
}

impl Input {
    pub fn open(path: &Path) -> Result<Self> {
        let shown = cli_command_kit::display_path(path);
        let metadata = path
            .metadata()
            .with_context(|| format!("inspect source {shown}"))?;
        if metadata.is_dir() {
            return Ok(Self::Directory(path.into()));
        }
        if !metadata.is_file() {
            bail!("source {shown} is neither a directory nor a regular ZIP file");
        }
        if !path
            .extension()
            .is_some_and(|extension| extension.eq_ignore_ascii_case("zip"))
        {
            bail!("source {shown} must be a directory or .zip file");
        }
        let file = File::open(path).with_context(|| format!("open source {shown}"))?;
        let archive = zip::ZipArchive::new(file).context("open ZIP archive")?;
        Ok(Self::Archive(Box::new(archive)))
    }

    /// Read one category and record whether it was loaded or skipped.
    pub fn rows(&mut self, name: &'static str, sources: &mut Vec<Source>) -> Result<Vec<Row>> {
        let (status, rows) = self.read(name)?;
        sources.push(Source { file: name, status });
        Ok(rows)
    }

    fn read(&mut self, name: &str) -> Result<(SourceStatus, Vec<Row>)> {
        match self {
            Self::Directory(path) => {
                let file = match File::open(path.join(name)) {
                    Ok(file) => file,
                    Err(error) if error.kind() == std::io::ErrorKind::NotFound => {
                        return Ok((SourceStatus::Missing, Vec::new()));
                    }
                    Err(error) => return Err(error).with_context(|| format!("open {name}")),
                };
                parse(file, name)
            }
            Self::Archive(archive) => {
                let mut matches = Vec::new();
                for (index, entry) in archive.file_names().enumerate() {
                    let entry = entry.context("read ZIP entry name")?;
                    if entry.rsplit('/').next() == Some(name) {
                        matches.push(index);
                    }
                }
                match matches.as_slice() {
                    [] => Ok((SourceStatus::Missing, Vec::new())),
                    [index] => parse(
                        archive
                            .by_index(*index)
                            .with_context(|| format!("open ZIP entry {name}"))?,
                        name,
                    ),
                    _ => bail!("ZIP contains multiple entries named {name}; source is ambiguous"),
                }
            }
        }
    }
}

fn parse(reader: impl Read, name: &str) -> Result<(SourceStatus, Vec<Row>)> {
    let marker = format!("\n{END_MARKER}\n");
    let mut reader = csv::ReaderBuilder::new()
        .flexible(true)
        .from_reader(reader.chain(marker.as_bytes()));
    let headers = reader
        .headers()
        .with_context(|| format!("read {name} headers"))?
        .clone();
    if headers.as_slice() == END_MARKER {
        return Ok((SourceStatus::Empty, Vec::new()));
    }
    let mut seen = BTreeSet::new();
    for header in &headers {
        if !seen.insert(header) {
            bail!("duplicate column in {name}");
        }
    }
    let mut rows = Vec::new();
    for record in reader.records() {
        let record = record.with_context(|| format!("read {name} record"))?;
        if record.as_slice() == END_MARKER {
            return Ok((SourceStatus::Loaded(rows.len()), rows));
        }
        if record.len() != headers.len() {
            bail!(
                "{name} record {} has {} fields; expected {}",
                rows.len() + 1,
                record.len(),
                headers.len()
            );
        }
        rows.push(
            headers
                .iter()
                .zip(record.iter())
                .map(|(key, value)| (key.into(), value.into()))
                .collect(),
        );
    }
    bail!("{name} ends inside a quoted field")
}
