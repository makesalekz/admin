# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 12-12-2023

### Added

- Added Contacts service to the service
- Added Iam service to the service
- Added Media service to the service
- Added Changelog

### Changed

- Moved additional info inside contact from inner field to outside, i.e.  
  from 
  ```
  {
    contact{
        ...
        user{...}
    }
  }
  ```
  to
  ```
  {
    contact{...}
    user{...}
  }
  ```
- Moved additional info inside userFull from inner field to outside, i.e.  
  from 
  ```
  {
    user{
        ...
        contact{...}
        relation{...}
        commonChat{...}
    }
  }
  ```
  to
  ```
  {
    user{...}
    contact{...}
    relation{...}
    commonChat{...}
  }
  ```