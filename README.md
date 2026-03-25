# DICOM Data Generator

Generate multiple DICOM files from a single source file with randomized metadata. Built for testing DICOM pipelines, PACS systems, and medical imaging workflows without needing real patient data.

## Why I Built This

Working with DICOM systems often requires large sets of test data with unique identifiers. Getting real DICOM datasets is slow, restricted, and raises privacy concerns. This tool takes one DICOM file and produces as many unique copies as you need, each with randomized patient info and study identifiers. No dependencies to install on your machine. Just Docker.

## How It Works

The tool copies your source DICOM file N times and uses `dcmodify` (from DCMTK) to rewrite the following tags on each copy:

| Tag | DICOM ID | What Changes |
|-----|----------|-------------|
| StudyInstanceUID | (0020,000D) | Unique study identifier |
| SeriesInstanceUID | (0020,000E) | Unique series identifier |
| SOPInstanceUID | (0008,0018) | Unique instance identifier |
| PatientID | (0010,0020) | Random 8-digit ID |
| PatientName | (0010,0010) | Random name from preset list |
| StudyDescription | (0008,1030) | Random description (CT Chest, MRI Brain, etc.) |

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose

That's it. Everything else runs inside the container.

## Quick Start

1. **Clone the repository**

```bash
git clone https://github.com/your-username/dicom-data-generator.git
cd dicom-data-generator
```

2. **Place your source DICOM file in the `input/` folder**

```bash
cp /path/to/your/file.dcm input/
```

3. **Build and run**

```bash
docker compose run generator /data/input/file.dcm 10
```

This generates 10 files in the `output/` folder: `output_1.dcm`, `output_2.dcm`, ..., `output_10.dcm`.

4. **Verify the output** (optional, requires dcmtk installed locally)

```bash
dcmdump output/output_1.dcm | grep -E "PatientID|PatientName|StudyInstanceUID"
```

## Project Structure

```
.
├── main.go              # All application logic (single file)
├── go.mod               # Go module (stdlib only, no external deps)
├── Dockerfile           # Multi-stage build: Go compile + Debian with dcmtk
├── docker-compose.yml   # Volume mappings for input/output
├── input/               # Place your source DICOM file here
└── output/              # Generated files appear here
```

## License

MIT
