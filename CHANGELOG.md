# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.7.0] - 05-01-2023

### Added [0.7.0]

- Added Events service to the service

### Changed [0.7.0]

Moved additional info from inner field to outer for endpoints:

- [`POST /v1/events`](openapi.yaml#/BffEvents/BffEvents_CreateEvent)
- [`GET /v1/events/{eventId}`](openapi.yaml#/BffEvents/BffEvents_GetEvent)
- [`PUT /v1/events/{eventId}`](openapi.yaml#/BffEvents/BffEvents_UpdateEvent)

from

```js
  {
    "event": {
        ...
        "owner": {...}
    }
  }
```

to

```js
  {
    "event": {...}
    "owner": {...}
  }
```

## [0.6.1] - 03-01-2024

### Fixed [0.6.1]

- fixed absence of ShortUser in CreateContact

## [0.6.0] - 03-01-2024

### Added [0.6.0]

- added ContactReply to UpdateContact
- added userShort to CreateContact

### Fixed [0.6.0]

- now when contact posted second time, it will be updated.
- fixed a bug, when label is null and method posts already existing contact

### Changed [0.6.0]

- Updated dependencies

## [0.5.0] - 26-12-2023

### Changed [0.5.0]

- Reworked ListContact in contacts service. Now it firstly sort by userId

### Added [0.5.0]

- Added new method CreateContact. Which creates single contact

## [0.4.1] - 22-12-2023

### Changed [0.4.1]

- Introdused goroutine leak back by not closing connection. This is due to reusage of connection when creating new.  
**TODO**: fix this when utils.Dialer will be changed

## [0.4.0] - 20-12-2023

### Added [0.4.0]

- Added Notification service to the service

### Changed [0.4.0]

- Updated dependencies
- Made small refactoring

## [0.3.3] - 14-12-2023

### Fixed [0.3.3]

- Fixed paginatate absense

## [0.3.2] - 14-12-2023

### Changed [0.3.2]

- Updated dependencies: iam, utils and media

## [0.3.1] - 14-12-2023

### Fixed [0.3.1]

- Fixed bug of trying to transfrom request into MediaUploadRequest

## [0.3.0] - 12-12-2023

### Added [0.3.0]

- Added Contacts service to the service
- Added Iam service to the service
- Added Media service to the service
- Added Changelog

### Changed [0.3.0]

- Moved additional info inside [`/v1/contacts/list`](openapi.yaml#/BffContacts/BffContacts_ListContacts) from inner field to outer, i.e.  
  from

```js
  {
    "contact": {
        ...
        "user": {...}
    }
  }
```

  to

```js
  {
    "contact": {...}
    "user": {...}
  }
```

- Moved additional info inside [`/v1/users/{userId}/full`](openapi.yaml#/BffIam/BffIam_GetUserFull) from inner field to outer, i.e.  
  from
  
```js
  {
    "user": {
        ...
        "contact": {...}
        "relation": {...}
        "commonChat": {...}
    }
  }
```

  to

```js
  {
    "user": {...}
    "contact": {...}
    "relation": {...}
    "commonChat": {...}
  }
```
