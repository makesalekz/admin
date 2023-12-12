<!-- Generator: Widdershins v4.0.1 -->

<h1 id="api"> v0.0.1</h1>

> Scroll down for example requests and responses.

<h1 id="api-bffcontacts">BffContacts</h1>

## BffContacts_CreateContacts

<a id="opIdBffContacts_CreateContacts"></a>

`POST /v1/contacts`

> Body parameter

```json
{
  "contacts": [
    {
      "phone": "string",
      "email": "string",
      "label": "string"
    }
  ]
}
```

<h3 id="bffcontacts_createcontacts-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[contacts.v1.CreateContactsRequest](#schemacontacts.v1.createcontactsrequest)|true|none|

> Example responses

> 200 Response

```json
{}
```

<h3 id="bffcontacts_createcontacts-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[contacts.v1.EmptyReply](#schemacontacts.v1.emptyreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffContacts_ListContacts

<a id="opIdBffContacts_ListContacts"></a>

`POST /v1/contacts/list`

ListContacts  
 Request: pagination request and query

> Body parameter

```json
{
  "query": "string",
  "withBlocked": true,
  "paginate": {
    "limit": 0,
    "fromId": "string",
    "fromLabel": "string"
  }
}
```

<h3 id="bffcontacts_listcontacts-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[contacts.v1.ListContactsRequest](#schemacontacts.v1.listcontactsrequest)|true|none|

> Example responses

> 200 Response

```json
{
  "contacts": [
    {
      "contact": {
        "id": "string",
        "phone": "string",
        "label": "string",
        "updatedAt": "string",
        "email": "string",
        "userId": "string",
        "createdAt": "string",
        "user": {
          "id": "string",
          "phone": "string",
          "email": "string",
          "name": "string",
          "avatar": "string",
          "lastLoginAt": "string"
        }
      },
      "user": {
        "id": "string",
        "phone": "string",
        "email": "string",
        "name": "string",
        "avatar": "string",
        "lastLoginAt": "string"
      }
    }
  ],
  "paginate": {
    "total": 0,
    "toLabel": "string",
    "toId": "string"
  }
}
```

<h3 id="bffcontacts_listcontacts-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[bff_cal_mobile.v1.ListContactsReply](#schemabff_cal_mobile.v1.listcontactsreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffContacts_GetLabelsByUserId

<a id="opIdBffContacts_GetLabelsByUserId"></a>

`POST /v1/contacts/user/labels`

GetLabels  
 Request: userId of whom we need to get all labels  
 Returns: list of labels which user has in our contacts, including the empty ones

> Body parameter

```json
{
  "userId": "string"
}
```

<h3 id="bffcontacts_getlabelsbyuserid-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[contacts.v1.GetLabelsByUserIdRequest](#schemacontacts.v1.getlabelsbyuseridrequest)|true|none|

> Example responses

> 200 Response

```json
{
  "labels": [
    "string"
  ]
}
```

<h3 id="bffcontacts_getlabelsbyuserid-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[contacts.v1.GetLabelsByUserIdResponse](#schemacontacts.v1.getlabelsbyuseridresponse)|

<aside class="success">
This operation does not require authentication
</aside>

## BffContacts_GetBlockedUsers

<a id="opIdBffContacts_GetBlockedUsers"></a>

`GET /v1/contacts/users/blocked/list`

> Example responses

> 200 Response

```json
{
  "users": [
    {
      "id": "string",
      "phone": "string",
      "email": "string",
      "name": "string",
      "avatar": "string",
      "lastLoginAt": "string"
    }
  ]
}
```

<h3 id="bffcontacts_getblockedusers-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[contacts.v1.BlockedUsersReply](#schemacontacts.v1.blockedusersreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffContacts_UpdateRelation

<a id="opIdBffContacts_UpdateRelation"></a>

`PUT /v1/contacts/users/{userId}/action`

> Body parameter

```json
{
  "userId": "string",
  "action": "string"
}
```

<h3 id="bffcontacts_updaterelation-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|userId|path|string|true|none|
|body|body|[contacts.v1.RelationUserRequest](#schemacontacts.v1.relationuserrequest)|true|none|

> Example responses

> 200 Response

```json
{}
```

<h3 id="bffcontacts_updaterelation-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[contacts.v1.EmptyReply](#schemacontacts.v1.emptyreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffContacts_UpdateContact

<a id="opIdBffContacts_UpdateContact"></a>

`PUT /v1/contacts/{contactId}`

> Body parameter

```json
{
  "contactId": "string",
  "label": "string"
}
```

<h3 id="bffcontacts_updatecontact-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|contactId|path|string|true|none|
|body|body|[contacts.v1.UpdateContactRequest](#schemacontacts.v1.updatecontactrequest)|true|none|

> Example responses

> 200 Response

```json
{}
```

<h3 id="bffcontacts_updatecontact-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[contacts.v1.EmptyReply](#schemacontacts.v1.emptyreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffContacts_DeleteContact

<a id="opIdBffContacts_DeleteContact"></a>

`DELETE /v1/contacts/{contactId}`

<h3 id="bffcontacts_deletecontact-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|contactId|path|string|true|none|

> Example responses

> 200 Response

```json
{}
```

<h3 id="bffcontacts_deletecontact-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[contacts.v1.EmptyReply](#schemacontacts.v1.emptyreply)|

<aside class="success">
This operation does not require authentication
</aside>

<h1 id="api-bffiam">BffIam</h1>

## BffIam_AuthByCode

<a id="opIdBffIam_AuthByCode"></a>

`POST /v1/auth/code`

Auth by Code  
 after you authorized bu phone, you suppose to enter code that you've got here  
 request: id from AuthByPhone, code from message  
 returns: bearer token

> Body parameter

```json
{
  "userId": "string",
  "code": "string"
}
```

<h3 id="bffiam_authbycode-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[iam.v1.AuthByCodeRequest](#schemaiam.v1.authbycoderequest)|true|none|

> Example responses

> 200 Response

```json
{
  "accessToken": "string",
  "refreshToken": "string"
}
```

<h3 id="bffiam_authbycode-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.TokenReply](#schemaiam.v1.tokenreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_AuthByPhone

<a id="opIdBffIam_AuthByPhone"></a>

`POST /v1/auth/phone`

Auth by Phone  
 request: phone number  
 returns: id of newly created otp user

> Body parameter

```json
{
  "phone": "string"
}
```

<h3 id="bffiam_authbyphone-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[iam.v1.AuthByPhoneRequest](#schemaiam.v1.authbyphonerequest)|true|none|

> Example responses

> 200 Response

```json
{
  "userId": "string"
}
```

<h3 id="bffiam_authbyphone-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.AuthByPhoneReply](#schemaiam.v1.authbyphonereply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_RefreshToken

<a id="opIdBffIam_RefreshToken"></a>

`POST /v1/auth/token`

> Body parameter

```json
{
  "tenantId": "string"
}
```

<h3 id="bffiam_refreshtoken-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[iam.v1.TenantRequest](#schemaiam.v1.tenantrequest)|true|none|

> Example responses

> 200 Response

```json
{
  "accessToken": "string",
  "refreshToken": "string"
}
```

<h3 id="bffiam_refreshtoken-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.TokenReply](#schemaiam.v1.tokenreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_GetUsers

<a id="opIdBffIam_GetUsers"></a>

`POST /v1/users/list`

search goes by all fileds  
 t.m if you declare labels,emails,ids this method will return all
 users that has these fields

> Body parameter

```json
{
  "ids": [
    "string"
  ],
  "phones": [
    "string"
  ],
  "emails": [
    "string"
  ],
  "search": "string",
  "sort": {
    "field": "string",
    "descending": true
  },
  "paginate": {
    "limit": 0,
    "fromId": "string",
    "toId": "string",
    "aroundId": "string",
    "fromDate": "string",
    "toDate": "string",
    "aroundDate": "string",
    "fromLabel": "string",
    "descending": true,
    "page": 0
  }
}
```

<h3 id="bffiam_getusers-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[iam.v1.GetUsersRequest](#schemaiam.v1.getusersrequest)|true|none|

> Example responses

> 200 Response

```json
{
  "users": [
    {
      "id": "string",
      "phone": "string",
      "email": "string",
      "name": "string",
      "avatar": "string",
      "lastLoginAt": "string"
    }
  ]
}
```

<h3 id="bffiam_getusers-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.GetUsersReply](#schemaiam.v1.getusersreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_GetOwnProfile

<a id="opIdBffIam_GetOwnProfile"></a>

`GET /v1/users/me`

GetOwnProfile  
 This is self explanotory, returns own profile

> Example responses

> 200 Response

```json
{
  "user": {
    "id": "string",
    "name": "string",
    "bio": "string",
    "timezone": "string",
    "createdAt": "string",
    "updatedAt": "string",
    "lastLoginAt": "string",
    "isActive": true,
    "phone": "string",
    "email": "string",
    "avatar": "string",
    "bioUpdatedAt": "string",
    "contact": {
      "label": "string"
    },
    "relation": {
      "isBlocked": true,
      "isMuted": true
    },
    "commonChat": {
      "chatId": "string",
      "status": "string",
      "role": "string",
      "isPinned": true,
      "isMuted": true,
      "mutedTill": "string",
      "archivedAt": "string",
      "autoSave": true
    }
  },
  "contact": {
    "label": "string"
  },
  "relation": {
    "isBlocked": true,
    "isMuted": true
  },
  "commonChat": {
    "chatId": "string",
    "status": "string",
    "role": "string",
    "isPinned": true,
    "isMuted": true,
    "mutedTill": "string",
    "archivedAt": "string",
    "autoSave": true
  }
}
```

<h3 id="bffiam_getownprofile-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[bff_cal_mobile.v1.UserFullReply](#schemabff_cal_mobile.v1.userfullreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_UpdateOwnProfile

<a id="opIdBffIam_UpdateOwnProfile"></a>

`POST /v1/users/me`

UpdateOwnProfile  
 This is self explanotory, update own profile

> Body parameter

```json
{
  "phone": "string",
  "email": "string",
  "name": "string",
  "bio": "string",
  "avatar": "string",
  "timezone": "string",
  "withTenants": true
}
```

<h3 id="bffiam_updateownprofile-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[iam.v1.UpdateOwnProfileRequest](#schemaiam.v1.updateownprofilerequest)|true|none|

> Example responses

> 200 Response

```json
{
  "user": {
    "id": "string",
    "name": "string",
    "bio": "string",
    "timezone": "string",
    "createdAt": "string",
    "updatedAt": "string",
    "lastLoginAt": "string",
    "isActive": true,
    "phone": "string",
    "email": "string",
    "avatar": "string",
    "bioUpdatedAt": "string",
    "contact": {
      "label": "string"
    },
    "relation": {
      "isBlocked": true,
      "isMuted": true
    },
    "commonChat": {
      "chatId": "string",
      "status": "string",
      "role": "string",
      "isPinned": true,
      "isMuted": true,
      "mutedTill": "string",
      "archivedAt": "string",
      "autoSave": true
    }
  },
  "tenants": [
    {
      "id": "string",
      "name": "string"
    }
  ]
}
```

<h3 id="bffiam_updateownprofile-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.UserFullReply](#schemaiam.v1.userfullreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_DeleteOwnProfile

<a id="opIdBffIam_DeleteOwnProfile"></a>

`DELETE /v1/users/me`

DeleteOwnProfile  
 This is self explanotory, delete own profile

> Example responses

> 200 Response

```json
{}
```

<h3 id="bffiam_deleteownprofile-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[utils.v1.EmptyReply](#schemautils.v1.emptyreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_GetPrivacy

<a id="opIdBffIam_GetPrivacy"></a>

`GET /v1/users/me/privacy`

> Example responses

> 200 Response

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}
```

<h3 id="bffiam_getprivacy-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.PrivacyReply](#schemaiam.v1.privacyreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_UpdatePrivacy

<a id="opIdBffIam_UpdatePrivacy"></a>

`PUT /v1/users/me/privacy`

> Body parameter

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}
```

<h3 id="bffiam_updateprivacy-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[iam.v1.PrivacyRequest](#schemaiam.v1.privacyrequest)|true|none|

> Example responses

> 200 Response

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}
```

<h3 id="bffiam_updateprivacy-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.PrivacyReply](#schemaiam.v1.privacyreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_GetSettings

<a id="opIdBffIam_GetSettings"></a>

`GET /v1/users/me/settings`

> Example responses

> 200 Response

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}
```

<h3 id="bffiam_getsettings-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.SettingsReply](#schemaiam.v1.settingsreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_UpdateSettings

<a id="opIdBffIam_UpdateSettings"></a>

`PUT /v1/users/me/settings`

> Body parameter

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}
```

<h3 id="bffiam_updatesettings-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[iam.v1.SettingsRequest](#schemaiam.v1.settingsrequest)|true|none|

> Example responses

> 200 Response

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}
```

<h3 id="bffiam_updatesettings-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.SettingsReply](#schemaiam.v1.settingsreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_GetUser

<a id="opIdBffIam_GetUser"></a>

`GET /v1/users/{userId}`

GetUser  
 get single user

<h3 id="bffiam_getuser-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|userId|path|string|true|none|

> Example responses

> 200 Response

```json
{
  "user": {
    "id": "string",
    "phone": "string",
    "email": "string",
    "name": "string",
    "avatar": "string",
    "lastLoginAt": "string"
  }
}
```

<h3 id="bffiam_getuser-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[iam.v1.UserReply](#schemaiam.v1.userreply)|

<aside class="success">
This operation does not require authentication
</aside>

## BffIam_GetUserFull

<a id="opIdBffIam_GetUserFull"></a>

`GET /v1/users/{userId}/full`

GetUserFull  
 Returns full information about user  
 Request: userId of seeking user

<h3 id="bffiam_getuserfull-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|userId|path|string|true|none|

> Example responses

> 200 Response

```json
{
  "user": {
    "id": "string",
    "name": "string",
    "bio": "string",
    "timezone": "string",
    "createdAt": "string",
    "updatedAt": "string",
    "lastLoginAt": "string",
    "isActive": true,
    "phone": "string",
    "email": "string",
    "avatar": "string",
    "bioUpdatedAt": "string",
    "contact": {
      "label": "string"
    },
    "relation": {
      "isBlocked": true,
      "isMuted": true
    },
    "commonChat": {
      "chatId": "string",
      "status": "string",
      "role": "string",
      "isPinned": true,
      "isMuted": true,
      "mutedTill": "string",
      "archivedAt": "string",
      "autoSave": true
    }
  },
  "contact": {
    "label": "string"
  },
  "relation": {
    "isBlocked": true,
    "isMuted": true
  },
  "commonChat": {
    "chatId": "string",
    "status": "string",
    "role": "string",
    "isPinned": true,
    "isMuted": true,
    "mutedTill": "string",
    "archivedAt": "string",
    "autoSave": true
  }
}
```

<h3 id="bffiam_getuserfull-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[bff_cal_mobile.v1.UserFullReply](#schemabff_cal_mobile.v1.userfullreply)|

<aside class="success">
This operation does not require authentication
</aside>

<h1 id="api-bffmedia">BffMedia</h1>

## BffMedia_UploadMedia

<a id="opIdBffMedia_UploadMedia"></a>

`POST /v1/media`

> Body parameter

```json
{
  "content": "string",
  "fileName": "string",
  "filePath": "string"
}
```

<h3 id="bffmedia_uploadmedia-parameters">Parameters</h3>

|Name|In|Type|Required|Description|
|---|---|---|---|---|
|body|body|[media.v1.UploadMediaRequest](#schemamedia.v1.uploadmediarequest)|true|none|

> Example responses

> 200 Response

```json
{
  "media": {
    "id": "string",
    "ownerId": "string",
    "url": "string",
    "fileName": "string",
    "extension": "string",
    "size": 0,
    "width": 0,
    "height": 0,
    "duration": 0
  }
}
```

<h3 id="bffmedia_uploadmedia-responses">Responses</h3>

|Status|Meaning|Description|Schema|
|---|---|---|---|
|200|[OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)|OK|[media.v1.MediaReply](#schemamedia.v1.mediareply)|

<aside class="success">
This operation does not require authentication
</aside>

# Schemas

<h2 id="tocS_bff_cal_mobile.v1.Contact">bff_cal_mobile.v1.Contact</h2>
<!-- backwards compatibility -->
<a id="schemabff_cal_mobile.v1.contact"></a>
<a id="schema_bff_cal_mobile.v1.Contact"></a>
<a id="tocSbff_cal_mobile.v1.contact"></a>
<a id="tocsbff_cal_mobile.v1.contact"></a>

```json
{
  "contact": {
    "id": "string",
    "phone": "string",
    "label": "string",
    "updatedAt": "string",
    "email": "string",
    "userId": "string",
    "createdAt": "string",
    "user": {
      "id": "string",
      "phone": "string",
      "email": "string",
      "name": "string",
      "avatar": "string",
      "lastLoginAt": "string"
    }
  },
  "user": {
    "id": "string",
    "phone": "string",
    "email": "string",
    "name": "string",
    "avatar": "string",
    "lastLoginAt": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|contact|[contacts.v1.Contact](#schemacontacts.v1.contact)|false|none|none|
|user|[iam.v1.UserShort](#schemaiam.v1.usershort)|false|none|none|

<h2 id="tocS_bff_cal_mobile.v1.ContactForIam">bff_cal_mobile.v1.ContactForIam</h2>
<!-- backwards compatibility -->
<a id="schemabff_cal_mobile.v1.contactforiam"></a>
<a id="schema_bff_cal_mobile.v1.ContactForIam"></a>
<a id="tocSbff_cal_mobile.v1.contactforiam"></a>
<a id="tocsbff_cal_mobile.v1.contactforiam"></a>

```json
{
  "label": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|label|string|false|none|none|

<h2 id="tocS_bff_cal_mobile.v1.ListContactsReply">bff_cal_mobile.v1.ListContactsReply</h2>
<!-- backwards compatibility -->
<a id="schemabff_cal_mobile.v1.listcontactsreply"></a>
<a id="schema_bff_cal_mobile.v1.ListContactsReply"></a>
<a id="tocSbff_cal_mobile.v1.listcontactsreply"></a>
<a id="tocsbff_cal_mobile.v1.listcontactsreply"></a>

```json
{
  "contacts": [
    {
      "contact": {
        "id": "string",
        "phone": "string",
        "label": "string",
        "updatedAt": "string",
        "email": "string",
        "userId": "string",
        "createdAt": "string",
        "user": {
          "id": "string",
          "phone": "string",
          "email": "string",
          "name": "string",
          "avatar": "string",
          "lastLoginAt": "string"
        }
      },
      "user": {
        "id": "string",
        "phone": "string",
        "email": "string",
        "name": "string",
        "avatar": "string",
        "lastLoginAt": "string"
      }
    }
  ],
  "paginate": {
    "total": 0,
    "toLabel": "string",
    "toId": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|contacts|[[bff_cal_mobile.v1.Contact](#schemabff_cal_mobile.v1.contact)]|false|none|none|
|paginate|[contacts.v1.PaginateReply](#schemacontacts.v1.paginatereply)|false|none|none|

<h2 id="tocS_bff_cal_mobile.v1.Relation">bff_cal_mobile.v1.Relation</h2>
<!-- backwards compatibility -->
<a id="schemabff_cal_mobile.v1.relation"></a>
<a id="schema_bff_cal_mobile.v1.Relation"></a>
<a id="tocSbff_cal_mobile.v1.relation"></a>
<a id="tocsbff_cal_mobile.v1.relation"></a>

```json
{
  "isBlocked": true,
  "isMuted": true
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|isBlocked|boolean|false|none|none|
|isMuted|boolean|false|none|none|

<h2 id="tocS_bff_cal_mobile.v1.UserFullReply">bff_cal_mobile.v1.UserFullReply</h2>
<!-- backwards compatibility -->
<a id="schemabff_cal_mobile.v1.userfullreply"></a>
<a id="schema_bff_cal_mobile.v1.UserFullReply"></a>
<a id="tocSbff_cal_mobile.v1.userfullreply"></a>
<a id="tocsbff_cal_mobile.v1.userfullreply"></a>

```json
{
  "user": {
    "id": "string",
    "name": "string",
    "bio": "string",
    "timezone": "string",
    "createdAt": "string",
    "updatedAt": "string",
    "lastLoginAt": "string",
    "isActive": true,
    "phone": "string",
    "email": "string",
    "avatar": "string",
    "bioUpdatedAt": "string",
    "contact": {
      "label": "string"
    },
    "relation": {
      "isBlocked": true,
      "isMuted": true
    },
    "commonChat": {
      "chatId": "string",
      "status": "string",
      "role": "string",
      "isPinned": true,
      "isMuted": true,
      "mutedTill": "string",
      "archivedAt": "string",
      "autoSave": true
    }
  },
  "contact": {
    "label": "string"
  },
  "relation": {
    "isBlocked": true,
    "isMuted": true
  },
  "commonChat": {
    "chatId": "string",
    "status": "string",
    "role": "string",
    "isPinned": true,
    "isMuted": true,
    "mutedTill": "string",
    "archivedAt": "string",
    "autoSave": true
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|user|[iam.v1.User](#schemaiam.v1.user)|false|none|none|
|contact|[bff_cal_mobile.v1.ContactForIam](#schemabff_cal_mobile.v1.contactforiam)|false|none|field contains contact info|
|relation|[bff_cal_mobile.v1.Relation](#schemabff_cal_mobile.v1.relation)|false|none|field contains relation info|
|commonChat|[chats.v1.Membership](#schemachats.v1.membership)|false|none|field contains commonChat info|

<h2 id="tocS_chats.v1.Membership">chats.v1.Membership</h2>
<!-- backwards compatibility -->
<a id="schemachats.v1.membership"></a>
<a id="schema_chats.v1.Membership"></a>
<a id="tocSchats.v1.membership"></a>
<a id="tocschats.v1.membership"></a>

```json
{
  "chatId": "string",
  "status": "string",
  "role": "string",
  "isPinned": true,
  "isMuted": true,
  "mutedTill": "string",
  "archivedAt": "string",
  "autoSave": true
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|chatId|string|false|none|none|
|status|string|false|none|none|
|role|string|false|none|none|
|isPinned|boolean|false|none|none|
|isMuted|boolean|false|none|none|
|mutedTill|string|false|none|none|
|archivedAt|string|false|none|none|
|autoSave|boolean|false|none|none|

<h2 id="tocS_contacts.v1.BlockedUsersReply">contacts.v1.BlockedUsersReply</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.blockedusersreply"></a>
<a id="schema_contacts.v1.BlockedUsersReply"></a>
<a id="tocScontacts.v1.blockedusersreply"></a>
<a id="tocscontacts.v1.blockedusersreply"></a>

```json
{
  "users": [
    {
      "id": "string",
      "phone": "string",
      "email": "string",
      "name": "string",
      "avatar": "string",
      "lastLoginAt": "string"
    }
  ]
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|users|[[iam.v1.UserShort](#schemaiam.v1.usershort)]|false|none|none|

<h2 id="tocS_contacts.v1.Contact">contacts.v1.Contact</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.contact"></a>
<a id="schema_contacts.v1.Contact"></a>
<a id="tocScontacts.v1.contact"></a>
<a id="tocscontacts.v1.contact"></a>

```json
{
  "id": "string",
  "phone": "string",
  "label": "string",
  "updatedAt": "string",
  "email": "string",
  "userId": "string",
  "createdAt": "string",
  "user": {
    "id": "string",
    "phone": "string",
    "email": "string",
    "name": "string",
    "avatar": "string",
    "lastLoginAt": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|id|string|false|none|none|
|phone|string|false|none|none|
|label|string|false|none|none|
|updatedAt|string|false|none|none|
|email|string|false|none|none|
|userId|string|false|none|none|
|createdAt|string|false|none|none|
|user|[iam.v1.UserShort](#schemaiam.v1.usershort)|false|none|field contains user info|

<h2 id="tocS_contacts.v1.ContactDto">contacts.v1.ContactDto</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.contactdto"></a>
<a id="schema_contacts.v1.ContactDto"></a>
<a id="tocScontacts.v1.contactdto"></a>
<a id="tocscontacts.v1.contactdto"></a>

```json
{
  "phone": "string",
  "email": "string",
  "label": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|phone|string|false|none|none|
|email|string|false|none|none|
|label|string|false|none|none|

<h2 id="tocS_contacts.v1.CreateContactsRequest">contacts.v1.CreateContactsRequest</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.createcontactsrequest"></a>
<a id="schema_contacts.v1.CreateContactsRequest"></a>
<a id="tocScontacts.v1.createcontactsrequest"></a>
<a id="tocscontacts.v1.createcontactsrequest"></a>

```json
{
  "contacts": [
    {
      "phone": "string",
      "email": "string",
      "label": "string"
    }
  ]
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|contacts|[[contacts.v1.ContactDto](#schemacontacts.v1.contactdto)]|false|none|none|

<h2 id="tocS_contacts.v1.EmptyReply">contacts.v1.EmptyReply</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.emptyreply"></a>
<a id="schema_contacts.v1.EmptyReply"></a>
<a id="tocScontacts.v1.emptyreply"></a>
<a id="tocscontacts.v1.emptyreply"></a>

```json
{}

```

### Properties

*None*

<h2 id="tocS_contacts.v1.GetLabelsByUserIdRequest">contacts.v1.GetLabelsByUserIdRequest</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.getlabelsbyuseridrequest"></a>
<a id="schema_contacts.v1.GetLabelsByUserIdRequest"></a>
<a id="tocScontacts.v1.getlabelsbyuseridrequest"></a>
<a id="tocscontacts.v1.getlabelsbyuseridrequest"></a>

```json
{
  "userId": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|userId|string|false|none|none|

<h2 id="tocS_contacts.v1.GetLabelsByUserIdResponse">contacts.v1.GetLabelsByUserIdResponse</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.getlabelsbyuseridresponse"></a>
<a id="schema_contacts.v1.GetLabelsByUserIdResponse"></a>
<a id="tocScontacts.v1.getlabelsbyuseridresponse"></a>
<a id="tocscontacts.v1.getlabelsbyuseridresponse"></a>

```json
{
  "labels": [
    "string"
  ]
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|labels|[string]|false|none|none|

<h2 id="tocS_contacts.v1.ListContactsRequest">contacts.v1.ListContactsRequest</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.listcontactsrequest"></a>
<a id="schema_contacts.v1.ListContactsRequest"></a>
<a id="tocScontacts.v1.listcontactsrequest"></a>
<a id="tocscontacts.v1.listcontactsrequest"></a>

```json
{
  "query": "string",
  "withBlocked": true,
  "paginate": {
    "limit": 0,
    "fromId": "string",
    "fromLabel": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|query|string|false|none|A general string which will be used for search, similar to DB %LIKE%|
|withBlocked|boolean|false|none|none|
|paginate|[contacts.v1.PaginateRequest](#schemacontacts.v1.paginaterequest)|false|none|PaginationRequest: set both FromId and FromLabel  <br> \t use returned ToId and ToLabel in next request to get next page|

<h2 id="tocS_contacts.v1.PaginateReply">contacts.v1.PaginateReply</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.paginatereply"></a>
<a id="schema_contacts.v1.PaginateReply"></a>
<a id="tocScontacts.v1.paginatereply"></a>
<a id="tocscontacts.v1.paginatereply"></a>

```json
{
  "total": 0,
  "toLabel": "string",
  "toId": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|total|integer(int32)|false|none|none|
|toLabel|string|false|none|none|
|toId|string|false|none|none|

<h2 id="tocS_contacts.v1.PaginateRequest">contacts.v1.PaginateRequest</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.paginaterequest"></a>
<a id="schema_contacts.v1.PaginateRequest"></a>
<a id="tocScontacts.v1.paginaterequest"></a>
<a id="tocscontacts.v1.paginaterequest"></a>

```json
{
  "limit": 0,
  "fromId": "string",
  "fromLabel": "string"
}

```

PaginationRequest: set both FromId and FromLabel  
 \t use returned ToId and ToLabel in next request to get next page

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|limit|integer(int32)|false|none|none|
|fromId|string|false|none|none|
|fromLabel|string|false|none|none|

<h2 id="tocS_contacts.v1.RelationUserRequest">contacts.v1.RelationUserRequest</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.relationuserrequest"></a>
<a id="schema_contacts.v1.RelationUserRequest"></a>
<a id="tocScontacts.v1.relationuserrequest"></a>
<a id="tocscontacts.v1.relationuserrequest"></a>

```json
{
  "userId": "string",
  "action": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|userId|string|false|none|none|
|action|string|false|none|none|

<h2 id="tocS_contacts.v1.UpdateContactRequest">contacts.v1.UpdateContactRequest</h2>
<!-- backwards compatibility -->
<a id="schemacontacts.v1.updatecontactrequest"></a>
<a id="schema_contacts.v1.UpdateContactRequest"></a>
<a id="tocScontacts.v1.updatecontactrequest"></a>
<a id="tocscontacts.v1.updatecontactrequest"></a>

```json
{
  "contactId": "string",
  "label": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|contactId|string|false|none|none|
|label|string|false|none|none|

<h2 id="tocS_iam.v1.AuthByCodeRequest">iam.v1.AuthByCodeRequest</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.authbycoderequest"></a>
<a id="schema_iam.v1.AuthByCodeRequest"></a>
<a id="tocSiam.v1.authbycoderequest"></a>
<a id="tocsiam.v1.authbycoderequest"></a>

```json
{
  "userId": "string",
  "code": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|userId|string|false|none|none|
|code|string|false|none|none|

<h2 id="tocS_iam.v1.AuthByPhoneReply">iam.v1.AuthByPhoneReply</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.authbyphonereply"></a>
<a id="schema_iam.v1.AuthByPhoneReply"></a>
<a id="tocSiam.v1.authbyphonereply"></a>
<a id="tocsiam.v1.authbyphonereply"></a>

```json
{
  "userId": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|userId|string|false|none|none|

<h2 id="tocS_iam.v1.AuthByPhoneRequest">iam.v1.AuthByPhoneRequest</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.authbyphonerequest"></a>
<a id="schema_iam.v1.AuthByPhoneRequest"></a>
<a id="tocSiam.v1.authbyphonerequest"></a>
<a id="tocsiam.v1.authbyphonerequest"></a>

```json
{
  "phone": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|phone|string|false|none|none|

<h2 id="tocS_iam.v1.CommonChat">iam.v1.CommonChat</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.commonchat"></a>
<a id="schema_iam.v1.CommonChat"></a>
<a id="tocSiam.v1.commonchat"></a>
<a id="tocsiam.v1.commonchat"></a>

```json
{
  "chatId": "string",
  "status": "string",
  "role": "string",
  "isPinned": true,
  "isMuted": true,
  "mutedTill": "string",
  "archivedAt": "string",
  "autoSave": true
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|chatId|string|false|none|none|
|status|string|false|none|none|
|role|string|false|none|none|
|isPinned|boolean|false|none|none|
|isMuted|boolean|false|none|none|
|mutedTill|string|false|none|none|
|archivedAt|string|false|none|none|
|autoSave|boolean|false|none|none|

<h2 id="tocS_iam.v1.Contact">iam.v1.Contact</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.contact"></a>
<a id="schema_iam.v1.Contact"></a>
<a id="tocSiam.v1.contact"></a>
<a id="tocsiam.v1.contact"></a>

```json
{
  "label": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|label|string|false|none|none|

<h2 id="tocS_iam.v1.GetUsersReply">iam.v1.GetUsersReply</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.getusersreply"></a>
<a id="schema_iam.v1.GetUsersReply"></a>
<a id="tocSiam.v1.getusersreply"></a>
<a id="tocsiam.v1.getusersreply"></a>

```json
{
  "users": [
    {
      "id": "string",
      "phone": "string",
      "email": "string",
      "name": "string",
      "avatar": "string",
      "lastLoginAt": "string"
    }
  ]
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|users|[[iam.v1.UserShort](#schemaiam.v1.usershort)]|false|none|none|

<h2 id="tocS_iam.v1.GetUsersRequest">iam.v1.GetUsersRequest</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.getusersrequest"></a>
<a id="schema_iam.v1.GetUsersRequest"></a>
<a id="tocSiam.v1.getusersrequest"></a>
<a id="tocsiam.v1.getusersrequest"></a>

```json
{
  "ids": [
    "string"
  ],
  "phones": [
    "string"
  ],
  "emails": [
    "string"
  ],
  "search": "string",
  "sort": {
    "field": "string",
    "descending": true
  },
  "paginate": {
    "limit": 0,
    "fromId": "string",
    "toId": "string",
    "aroundId": "string",
    "fromDate": "string",
    "toDate": "string",
    "aroundDate": "string",
    "fromLabel": "string",
    "descending": true,
    "page": 0
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|ids|[string]|false|none|none|
|phones|[string]|false|none|none|
|emails|[string]|false|none|none|
|search|string|false|none|none|
|sort|[utils.v1.SortRequest](#schemautils.v1.sortrequest)|false|none|none|
|paginate|[utils.v1.PaginateRequest](#schemautils.v1.paginaterequest)|false|none|none|

<h2 id="tocS_iam.v1.PrivacyReply">iam.v1.PrivacyReply</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.privacyreply"></a>
<a id="schema_iam.v1.PrivacyReply"></a>
<a id="tocSiam.v1.privacyreply"></a>
<a id="tocsiam.v1.privacyreply"></a>

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|settings|object|false|none|none|
|» **additionalProperties**|string|false|none|none|

<h2 id="tocS_iam.v1.PrivacyRequest">iam.v1.PrivacyRequest</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.privacyrequest"></a>
<a id="schema_iam.v1.PrivacyRequest"></a>
<a id="tocSiam.v1.privacyrequest"></a>
<a id="tocsiam.v1.privacyrequest"></a>

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|settings|object|false|none|none|
|» **additionalProperties**|string|false|none|none|

<h2 id="tocS_iam.v1.Relation">iam.v1.Relation</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.relation"></a>
<a id="schema_iam.v1.Relation"></a>
<a id="tocSiam.v1.relation"></a>
<a id="tocsiam.v1.relation"></a>

```json
{
  "isBlocked": true,
  "isMuted": true
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|isBlocked|boolean|false|none|none|
|isMuted|boolean|false|none|none|

<h2 id="tocS_iam.v1.SettingsReply">iam.v1.SettingsReply</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.settingsreply"></a>
<a id="schema_iam.v1.SettingsReply"></a>
<a id="tocSiam.v1.settingsreply"></a>
<a id="tocsiam.v1.settingsreply"></a>

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|settings|object|false|none|none|
|» **additionalProperties**|string|false|none|none|

<h2 id="tocS_iam.v1.SettingsRequest">iam.v1.SettingsRequest</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.settingsrequest"></a>
<a id="schema_iam.v1.SettingsRequest"></a>
<a id="tocSiam.v1.settingsrequest"></a>
<a id="tocsiam.v1.settingsrequest"></a>

```json
{
  "settings": {
    "property1": "string",
    "property2": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|settings|object|false|none|none|
|» **additionalProperties**|string|false|none|none|

<h2 id="tocS_iam.v1.TenantRequest">iam.v1.TenantRequest</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.tenantrequest"></a>
<a id="schema_iam.v1.TenantRequest"></a>
<a id="tocSiam.v1.tenantrequest"></a>
<a id="tocsiam.v1.tenantrequest"></a>

```json
{
  "tenantId": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|tenantId|string|false|none|none|

<h2 id="tocS_iam.v1.TenantShort">iam.v1.TenantShort</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.tenantshort"></a>
<a id="schema_iam.v1.TenantShort"></a>
<a id="tocSiam.v1.tenantshort"></a>
<a id="tocsiam.v1.tenantshort"></a>

```json
{
  "id": "string",
  "name": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|id|string|false|none|none|
|name|string|false|none|none|

<h2 id="tocS_iam.v1.TokenReply">iam.v1.TokenReply</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.tokenreply"></a>
<a id="schema_iam.v1.TokenReply"></a>
<a id="tocSiam.v1.tokenreply"></a>
<a id="tocsiam.v1.tokenreply"></a>

```json
{
  "accessToken": "string",
  "refreshToken": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|accessToken|string|false|none|none|
|refreshToken|string|false|none|none|

<h2 id="tocS_iam.v1.UpdateOwnProfileRequest">iam.v1.UpdateOwnProfileRequest</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.updateownprofilerequest"></a>
<a id="schema_iam.v1.UpdateOwnProfileRequest"></a>
<a id="tocSiam.v1.updateownprofilerequest"></a>
<a id="tocsiam.v1.updateownprofilerequest"></a>

```json
{
  "phone": "string",
  "email": "string",
  "name": "string",
  "bio": "string",
  "avatar": "string",
  "timezone": "string",
  "withTenants": true
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|phone|string|false|none|none|
|email|string|false|none|none|
|name|string|false|none|none|
|bio|string|false|none|none|
|avatar|string|false|none|none|
|timezone|string|false|none|none|
|withTenants|boolean|false|none|none|

<h2 id="tocS_iam.v1.User">iam.v1.User</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.user"></a>
<a id="schema_iam.v1.User"></a>
<a id="tocSiam.v1.user"></a>
<a id="tocsiam.v1.user"></a>

```json
{
  "id": "string",
  "name": "string",
  "bio": "string",
  "timezone": "string",
  "createdAt": "string",
  "updatedAt": "string",
  "lastLoginAt": "string",
  "isActive": true,
  "phone": "string",
  "email": "string",
  "avatar": "string",
  "bioUpdatedAt": "string",
  "contact": {
    "label": "string"
  },
  "relation": {
    "isBlocked": true,
    "isMuted": true
  },
  "commonChat": {
    "chatId": "string",
    "status": "string",
    "role": "string",
    "isPinned": true,
    "isMuted": true,
    "mutedTill": "string",
    "archivedAt": "string",
    "autoSave": true
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|id|string|false|none|none|
|name|string|false|none|none|
|bio|string|false|none|none|
|timezone|string|false|none|none|
|createdAt|string|false|none|none|
|updatedAt|string|false|none|none|
|lastLoginAt|string|false|none|none|
|isActive|boolean|false|none|none|
|phone|string|false|none|none|
|email|string|false|none|none|
|avatar|string|false|none|none|
|bioUpdatedAt|string|false|none|none|
|contact|[iam.v1.Contact](#schemaiam.v1.contact)|false|none|field contains contact info|
|relation|[iam.v1.Relation](#schemaiam.v1.relation)|false|none|field contains relation info|
|commonChat|[iam.v1.CommonChat](#schemaiam.v1.commonchat)|false|none|field contains commonChat info|

<h2 id="tocS_iam.v1.UserFullReply">iam.v1.UserFullReply</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.userfullreply"></a>
<a id="schema_iam.v1.UserFullReply"></a>
<a id="tocSiam.v1.userfullreply"></a>
<a id="tocsiam.v1.userfullreply"></a>

```json
{
  "user": {
    "id": "string",
    "name": "string",
    "bio": "string",
    "timezone": "string",
    "createdAt": "string",
    "updatedAt": "string",
    "lastLoginAt": "string",
    "isActive": true,
    "phone": "string",
    "email": "string",
    "avatar": "string",
    "bioUpdatedAt": "string",
    "contact": {
      "label": "string"
    },
    "relation": {
      "isBlocked": true,
      "isMuted": true
    },
    "commonChat": {
      "chatId": "string",
      "status": "string",
      "role": "string",
      "isPinned": true,
      "isMuted": true,
      "mutedTill": "string",
      "archivedAt": "string",
      "autoSave": true
    }
  },
  "tenants": [
    {
      "id": "string",
      "name": "string"
    }
  ]
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|user|[iam.v1.User](#schemaiam.v1.user)|false|none|none|
|tenants|[[iam.v1.TenantShort](#schemaiam.v1.tenantshort)]|false|none|none|

<h2 id="tocS_iam.v1.UserReply">iam.v1.UserReply</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.userreply"></a>
<a id="schema_iam.v1.UserReply"></a>
<a id="tocSiam.v1.userreply"></a>
<a id="tocsiam.v1.userreply"></a>

```json
{
  "user": {
    "id": "string",
    "phone": "string",
    "email": "string",
    "name": "string",
    "avatar": "string",
    "lastLoginAt": "string"
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|user|[iam.v1.UserShort](#schemaiam.v1.usershort)|false|none|none|

<h2 id="tocS_iam.v1.UserShort">iam.v1.UserShort</h2>
<!-- backwards compatibility -->
<a id="schemaiam.v1.usershort"></a>
<a id="schema_iam.v1.UserShort"></a>
<a id="tocSiam.v1.usershort"></a>
<a id="tocsiam.v1.usershort"></a>

```json
{
  "id": "string",
  "phone": "string",
  "email": "string",
  "name": "string",
  "avatar": "string",
  "lastLoginAt": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|id|string|false|none|none|
|phone|string|false|none|none|
|email|string|false|none|none|
|name|string|false|none|none|
|avatar|string|false|none|none|
|lastLoginAt|string|false|none|none|

<h2 id="tocS_media.v1.Media">media.v1.Media</h2>
<!-- backwards compatibility -->
<a id="schemamedia.v1.media"></a>
<a id="schema_media.v1.Media"></a>
<a id="tocSmedia.v1.media"></a>
<a id="tocsmedia.v1.media"></a>

```json
{
  "id": "string",
  "ownerId": "string",
  "url": "string",
  "fileName": "string",
  "extension": "string",
  "size": 0,
  "width": 0,
  "height": 0,
  "duration": 0
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|id|string|false|none|none|
|ownerId|string|false|none|none|
|url|string|false|none|none|
|fileName|string|false|none|none|
|extension|string|false|none|none|
|size|integer(int32)|false|none|none|
|width|integer(int32)|false|none|none|
|height|integer(int32)|false|none|none|
|duration|number(float)|false|none|none|

<h2 id="tocS_media.v1.MediaReply">media.v1.MediaReply</h2>
<!-- backwards compatibility -->
<a id="schemamedia.v1.mediareply"></a>
<a id="schema_media.v1.MediaReply"></a>
<a id="tocSmedia.v1.mediareply"></a>
<a id="tocsmedia.v1.mediareply"></a>

```json
{
  "media": {
    "id": "string",
    "ownerId": "string",
    "url": "string",
    "fileName": "string",
    "extension": "string",
    "size": 0,
    "width": 0,
    "height": 0,
    "duration": 0
  }
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|media|[media.v1.Media](#schemamedia.v1.media)|false|none|none|

<h2 id="tocS_media.v1.UploadMediaRequest">media.v1.UploadMediaRequest</h2>
<!-- backwards compatibility -->
<a id="schemamedia.v1.uploadmediarequest"></a>
<a id="schema_media.v1.UploadMediaRequest"></a>
<a id="tocSmedia.v1.uploadmediarequest"></a>
<a id="tocsmedia.v1.uploadmediarequest"></a>

```json
{
  "content": "string",
  "fileName": "string",
  "filePath": "string"
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|content|string|false|none|none|
|fileName|string|false|none|none|
|filePath|string|false|none|none|

<h2 id="tocS_utils.v1.EmptyReply">utils.v1.EmptyReply</h2>
<!-- backwards compatibility -->
<a id="schemautils.v1.emptyreply"></a>
<a id="schema_utils.v1.EmptyReply"></a>
<a id="tocSutils.v1.emptyreply"></a>
<a id="tocsutils.v1.emptyreply"></a>

```json
{}

```

### Properties

*None*

<h2 id="tocS_utils.v1.PaginateRequest">utils.v1.PaginateRequest</h2>
<!-- backwards compatibility -->
<a id="schemautils.v1.paginaterequest"></a>
<a id="schema_utils.v1.PaginateRequest"></a>
<a id="tocSutils.v1.paginaterequest"></a>
<a id="tocsutils.v1.paginaterequest"></a>

```json
{
  "limit": 0,
  "fromId": "string",
  "toId": "string",
  "aroundId": "string",
  "fromDate": "string",
  "toDate": "string",
  "aroundDate": "string",
  "fromLabel": "string",
  "descending": true,
  "page": 0
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|limit|integer(int32)|false|none|none|
|fromId|string|false|none|none|
|toId|string|false|none|none|
|aroundId|string|false|none|none|
|fromDate|string|false|none|none|
|toDate|string|false|none|none|
|aroundDate|string|false|none|none|
|fromLabel|string|false|none|none|
|descending|boolean|false|none|none|
|page|integer(int32)|false|none|none|

<h2 id="tocS_utils.v1.SortRequest">utils.v1.SortRequest</h2>
<!-- backwards compatibility -->
<a id="schemautils.v1.sortrequest"></a>
<a id="schema_utils.v1.SortRequest"></a>
<a id="tocSutils.v1.sortrequest"></a>
<a id="tocsutils.v1.sortrequest"></a>

```json
{
  "field": "string",
  "descending": true
}

```

### Properties

|Name|Type|Required|Restrictions|Description|
|---|---|---|---|---|
|field|string|false|none|none|
|descending|boolean|false|none|none|

