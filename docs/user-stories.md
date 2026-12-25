# User stories

Full user stories and acceptance criteria for the CVWO 2027 web forum. The mid-assignment write-up lists the stories only; the acceptance criteria are here.

Priorities use MoSCoW (Must, Should, Could). Every create, edit and delete story also has: **Given** the user is not logged in, **When** they send the request, **Then** the API returns 401. All API paths are prefixed with `/api`.

## Timeline

| Stage | Dates | Stories | Focus |
|---|---|---|---|
| Stage 1 | Until 27 Dec | US-01 to US-05 | Auth and profile |
| Stage 2 | 28 Dec to 5 Jan | US-07 to US-13 | Topics; browse, read and create posts |
| Stage 3 | 6 to 14 Jan | US-14 to US-20 | Edit and delete posts, comments, ownership checks |
| Stage 4 | 15 to 24 Jan | US-06, US-21, US-22 (if time) | Deployment with CI/CD, README, final write-up |

The mid-assignment write-up is due 3 Jan (during Stage 2); the final submission is due 24 Jan.

## Summary

| ID | User story | Priority | Stage |
|---|---|---|---|
| [US-01](#us-01) | As a guest, I want to register with a username and password so that I have an identity that my posts and comments are attributed to. | Must | Stage 1 |
| [US-02](#us-02) | As a registered user, I want to log in with my username and password so that I can post, comment and manage my own content. | Must | Stage 1 |
| [US-03](#us-03) | As a registered user, I want to log out so that nobody else using this device can act as me. | Must | Stage 1 |
| [US-04](#us-04) | As a registered user, I want to view my profile so that I can check how other users see me. | Should | Stage 1 |
| [US-05](#us-05) | As a registered user, I want to change my display name so that other users see the name I want to be known by. | Should | Stage 1 |
| [US-06](#us-06) | As a registered user, I want to delete my account so that I can leave the forum when I no longer use it. | Could | Stage 4 |
| [US-07](#us-07) | As a guest, I want to see a list of all topics so that I can find a discussion I'm interested in. | Must | Stage 2 |
| [US-08](#us-08) | As a registered user, I want to create a new topic so that there is a place for discussions on a subject that isn't covered yet. | Must | Stage 2 |
| [US-09](#us-09) | As a topic creator, I want to edit my topic's title and description so that the topic stays accurate as the discussion changes. | Must | Stage 2 |
| [US-10](#us-10) | As a topic creator, I want to delete my topic when it has no posts so that I can remove a topic I created by mistake. | Must | Stage 2 |
| [US-11](#us-11) | As a guest, I want to see the posts in a topic so that I can follow the discussion on that subject. | Must | Stage 2 |
| [US-12](#us-12) | As a guest, I want to read a post so that I can see the full post before joining the discussion. | Must | Stage 2 |
| [US-13](#us-13) | As a registered user, I want to create a post in a topic so that I can start a discussion with others. | Must | Stage 2 |
| [US-14](#us-14) | As a post author, I want to edit my own post so that I can fix mistakes or add information without starting a new post. | Must | Stage 3 |
| [US-15](#us-15) | As a post author, I want to delete my own post so that I can remove something I no longer want public. | Must | Stage 3 |
| [US-16](#us-16) | As a registered user, I want to be the only one who can edit or delete my posts and comments so that nobody can change or remove what I wrote. | Must | Stage 3 |
| [US-17](#us-17) | As a guest, I want to see the comments on a post so that I can follow the replies before adding my own. | Must | Stage 3 |
| [US-18](#us-18) | As a registered user, I want to comment on a post so that I can reply to the discussion. | Must | Stage 3 |
| [US-19](#us-19) | As a comment author, I want to edit my own comment so that I can correct what I said. | Must | Stage 3 |
| [US-20](#us-20) | As a comment author, I want to delete my own comment so that I can take back something I no longer want to say. | Must | Stage 3 |
| [US-21](#us-21) | As a guest, I want to sign in with my Google account so that I don't need to create and remember another password. | Could | Stage 4 |
| [US-22](#us-22) | As a registered user, I want to stay logged in on my device until I log out so that I don't have to keep re-entering my password, and logging out really ends my session. | Could | Stage 4 |


## Authentication

### US-01

**As a guest, I want to register with a username and password so that I have an identity that my posts and comments are attributed to.**

- **Priority:** Must
- **Stage:** Stage 1
- **Brief requirement:** Authentication
- **API:** `POST /auth/register`
- **Page:** /register page

**Acceptance criteria**

- **Given** I am a guest on the register page  
  **When** I submit an unused username of 1-30 characters and a password of 15-64 characters  
  **Then** my account is created, I am logged in, and I land on the topic list
- **Given** the username is already taken (case-insensitive)  
  **When** I submit  
  **Then** I see 'Username already exists', no account is created, and my input stays in the form
- **Given** my username is over 30 characters, or my password is shorter than 15 or longer than 64 characters  
  **When** I submit  
  **Then** I see the length rule, and the API returns 400 even if the UI check is bypassed
- **Given** my username or display name contains an emoji, a control character (such as a line break) or an invisible character  
  **When** I submit  
  **Then** the API returns 400 and I see the rule. Letters in any language, spaces and symbols such as € are allowed
- **Given** my password is 64 characters or fewer but over 72 bytes (possible with emoji or non-Latin characters)  
  **When** I submit  
  **Then** the API returns 400, because bcrypt ignores everything after 72 bytes

### US-02

**As a registered user, I want to log in with my username and password so that I can post, comment and manage my own content.**

- **Priority:** Must
- **Stage:** Stage 1
- **Brief requirement:** Authentication
- **API:** `POST /auth/login`
- **Page:** /login page

**Acceptance criteria**

- **Given** I am a registered user on the login page  
  **When** I submit my correct username and password  
  **Then** I am logged in, my display name shows in the header, and I land on the topic list
- **Given** I submit a wrong password or an unknown username  
  **When** I submit  
  **Then** I see one generic 'Invalid username or password' message that doesn't say which was wrong, and no session is created
- **Given** I am logged in and keep using the forum  
  **When** my session has less than 30 minutes left and I make a request  
  **Then** my session is renewed for another hour without asking me to log in again
- **Given** I have been inactive for over 1 hour, or I logged in more than 7 days ago  
  **When** I make a login-only request  
  **Then** the API returns 401 and I am sent to the login page

### US-03

**As a registered user, I want to log out so that nobody else using this device can act as me.**

- **Priority:** Must
- **Stage:** Stage 1
- **Brief requirement:** Authentication
- **API:** `POST /auth/logout`
- **Page:** Header on every page ('Log out' button)

**Acceptance criteria**

- **Given** I am logged in  
  **When** I click 'Log out' in the header  
  **Then** my session cookie is cleared and I am redirected to the login page
- **Given** I have logged out  
  **When** the browser calls a login-only endpoint (e.g. GET /users/me)  
  **Then** the API returns 401

## Profile

### US-04

**As a registered user, I want to view my profile so that I can check how other users see me.**

- **Priority:** Should
- **Stage:** Stage 1
- **Brief requirement:** Extra feature
- **API:** `GET /users/me`
- **Page:** /profile page

**Acceptance criteria**

- **Given** I am logged in  
  **When** I open my profile page  
  **Then** I see my username, display name and the date I joined
- **Given** I have no display name  
  **When** I open my profile  
  **Then** my username is shown as my display name
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

### US-05

**As a registered user, I want to change my display name so that other users see the name I want to be known by.**

- **Priority:** Should
- **Stage:** Stage 1
- **Brief requirement:** Extra feature
- **API:** `PATCH /users/me`
- **Page:** /profile page

**Acceptance criteria**

- **Given** I am logged in on my profile page  
  **When** I save a new display name of 1-50 characters  
  **Then** it is saved and shows in the header and on my posts and comments
- **Given** I clear the display name  
  **When** I save  
  **Then** my username is shown instead
- **Given** the display name is over 50 characters  
  **When** I save  
  **Then** the API returns 400 and nothing changes
- **Given** the display name contains an emoji, a control character (such as a line break) or an invisible character  
  **When** I save  
  **Then** the API returns 400 and nothing changes
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

### US-06

**As a registered user, I want to delete my account so that I can leave the forum when I no longer use it.**

- **Priority:** Could
- **Stage:** Stage 4
- **Brief requirement:** Extra feature
- **API:** `DELETE /users/me`
- **Page:** /profile page

**Acceptance criteria**

- **Given** I signed up with a username and password  
  **When** I confirm 'Delete account' by re-entering my password  
  **Then** my account is soft-deleted, I am logged out, and I can't log in again
- **Given** I signed up with Google  
  **When** I confirm 'Delete account' by signing in with Google again  
  **Then** my account is soft-deleted and I am logged out, provided that Google sign-in happened in the last 5 minutes
- **Given** I signed up with Google  
  **When** my last Google sign-in is older than 5 minutes, or I cancel on Google's page  
  **Then** the API returns 403 and nothing is deleted
- **Given** my account is deleted  
  **When** anyone views my old posts or comments  
  **Then** they stay visible and the author shows as '[deleted user]'
- **Given** my account is deleted  
  **When** someone tries to register my old username  
  **Then** they see 'Username already exists'
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

## Topics

### US-07

**As a guest, I want to see a list of all topics so that I can find a discussion I'm interested in.**

- **Priority:** Must
- **Stage:** Stage 2
- **Brief requirement:** Topic CRUD
- **API:** `GET /topics`
- **Page:** /topics page (home)

**Acceptance criteria**

- **Given** I open the forum, logged in or not  
  **When** the topic list loads  
  **Then** I see every topic's title and description
- **Given** there are no topics yet  
  **When** the list loads  
  **Then** I see 'No topics yet' and, if logged in, a 'Create topic' button

### US-08

**As a registered user, I want to create a new topic so that there is a place for discussions on a subject that isn't covered yet.**

- **Priority:** Must
- **Stage:** Stage 2
- **Brief requirement:** Topic CRUD
- **API:** `POST /topics`
- **Page:** /topics page ('Create topic' dialog)

**Acceptance criteria**

- **Given** I am logged in  
  **When** I submit a title of 1-50 characters and an optional description  
  **Then** the topic is created, I am its creator, and I am taken to it
- **Given** a topic with the same title exists (case-insensitive)  
  **When** I submit  
  **Then** the API returns 409 and I see 'Topic already exists'
- **Given** the title is empty or over 50 characters  
  **When** I submit  
  **Then** the API returns 400 and I see the rule
- **Given** the title or description contains an emoji, or the title has only invisible characters  
  **When** I submit  
  **Then** the API returns 400 and I see the rule
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

### US-09

**As a topic creator, I want to edit my topic's title and description so that the topic stays accurate as the discussion changes.**

- **Priority:** Must
- **Stage:** Stage 2
- **Brief requirement:** Topic CRUD
- **API:** `PATCH /topics/{topicId}`
- **Page:** /topics/{topicId} page (Edit button, creator only)

**Acceptance criteria**

- **Given** I created the topic  
  **When** I save a valid new title or description  
  **Then** the changes are saved and shown
- **Given** I am logged in but did not create the topic  
  **When** I send PATCH /topics/{topicId}  
  **Then** the API returns 403 and nothing changes
- **Given** the new title is taken by another topic  
  **When** I save  
  **Then** the API returns 409
- **Given** the new title or description contains an emoji, or the new title has only invisible characters  
  **When** I save  
  **Then** the API returns 400 and nothing changes
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

### US-10

**As a topic creator, I want to delete my topic when it has no posts so that I can remove a topic I created by mistake.**

- **Priority:** Must
- **Stage:** Stage 2
- **Brief requirement:** Topic CRUD
- **API:** `DELETE /topics/{topicId}`
- **Page:** /topics/{topicId} page (Delete button, creator only)

**Acceptance criteria**

- **Given** I created the topic and it has no posts  
  **When** I confirm 'Delete topic'  
  **Then** the topic is permanently removed, it disappears from the topic list, its URL shows 'Topic not found', and I return to the topic list
- **Given** the topic has at least one post  
  **When** I try to delete it  
  **Then** the API returns 409 TOPIC_NOT_EMPTY and I see 'Topics with posts can't be deleted'
- **Given** someone creates a post while I am deleting the topic  
  **When** both requests run  
  **Then** either the delete fails with 409 or the post is refused with 404; never a post in a deleted topic
- **Given** I am logged in but did not create the topic  
  **When** I send DELETE /topics/{topicId}  
  **Then** the API returns 403
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

## Posts

### US-11

**As a guest, I want to see the posts in a topic so that I can follow the discussion on that subject.**

- **Priority:** Must
- **Stage:** Stage 2
- **Brief requirement:** Post CRUD
- **API:** `GET /topics/{topicId}`, `GET /topics/{topicId}/posts?page=&pageSize=`
- **Page:** /topics/{topicId} page

**Acceptance criteria**

- **Given** I open a topic  
  **When** the page loads  
  **Then** I see the topic's title and description, then its posts, newest first, 20 per page, with title, author and time
- **Given** the topic doesn't exist  
  **When** I open its URL  
  **Then** I see a 'Topic not found' page (API 404)

### US-12

**As a guest, I want to read a post so that I can see the full post before joining the discussion.**

- **Priority:** Must
- **Stage:** Stage 2
- **Brief requirement:** Post CRUD
- **API:** `GET /posts/{postId}`
- **Page:** /posts/{postId} page

**Acceptance criteria**

- **Given** I open a post  
  **When** the page loads  
  **Then** I see its title, body, author, time, and an 'edited' marker if it was changed
- **Given** the post doesn't exist or was deleted  
  **When** I open its URL  
  **Then** I see 'Post not found' (API 404)

### US-13

**As a registered user, I want to create a post in a topic so that I can start a discussion with others.**

- **Priority:** Must
- **Stage:** Stage 2
- **Brief requirement:** Post CRUD
- **API:** `POST /topics/{topicId}/posts`
- **Page:** /topics/{topicId} page ('New post' button)

**Acceptance criteria**

- **Given** I am logged in and viewing a topic  
  **When** I submit a title of 1-200 characters and a body of 1-10,000 characters  
  **Then** the post is created in that topic, I am its author, and I am taken to it
- **Given** the title is empty or over 200 characters, or the body is empty or over 10,000  
  **When** I submit  
  **Then** the API returns 400 and I see the rule
- **Given** the title or body contains an emoji, or has only invisible characters  
  **When** I submit  
  **Then** the API returns 400 and I see the rule
- **Given** the topic doesn't exist  
  **When** I submit  
  **Then** the API returns 404
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

### US-14

**As a post author, I want to edit my own post so that I can fix mistakes or add information without starting a new post.**

- **Priority:** Must
- **Stage:** Stage 3
- **Brief requirement:** Post CRUD
- **API:** `PATCH /posts/{postId}`
- **Page:** /posts/{postId} page (Edit button, author only)

**Acceptance criteria**

- **Given** I wrote the post  
  **When** I save a new title (1-200) or body (1-10,000 characters)  
  **Then** it is updated and shows 'edited'
- **Given** the new title or body is empty or too long  
  **When** I save  
  **Then** the API returns 400 and nothing changes
- **Given** the new title or body contains an emoji, or has only invisible characters  
  **When** I save  
  **Then** the API returns 400 and nothing changes
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

### US-15

**As a post author, I want to delete my own post so that I can remove something I no longer want public.**

- **Priority:** Must
- **Stage:** Stage 3
- **Brief requirement:** Post CRUD
- **API:** `DELETE /posts/{postId}`
- **Page:** /posts/{postId} page (Delete button, author only)

**Acceptance criteria**

- **Given** I wrote the post  
  **When** I click 'Delete'  
  **Then** a dialog warns that the post and all its comments will be permanently deleted
- **Given** I wrote the post  
  **When** I confirm 'Delete'  
  **Then** the post and all its comments are permanently removed in one transaction, it disappears from the topic, and its URL shows 'Post not found'
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

## Permissions & ownership

### US-16

**As a registered user, I want to be the only one who can edit or delete my posts and comments so that nobody can change or remove what I wrote.**

- **Priority:** Must
- **Stage:** Stage 3
- **Brief requirement:** Only owners edit/delete posts & comments (backend-enforced)
- **API:** `PATCH /posts/{postId}`, `DELETE /posts/{postId}`, `PATCH /comments/{commentId}`, `DELETE /comments/{commentId}`
- **Page:** /posts/{postId} page (Edit/Delete hidden for non-authors)

**Acceptance criteria**

- **Given** I am logged in but am NOT the author of a post  
  **When** I send PATCH or DELETE /posts/{postId} directly (bypassing the UI)  
  **Then** the API returns 403 and the post is unchanged
- **Given** I am logged in but am NOT the author of a comment  
  **When** I send PATCH or DELETE /comments/{commentId}  
  **Then** the API returns 403 and the comment is unchanged
- **Given** I am not the author  
  **When** I view the post or comment  
  **Then** no Edit or Delete buttons are shown

## Comments

### US-17

**As a guest, I want to see the comments on a post so that I can follow the replies before adding my own.**

- **Priority:** Must
- **Stage:** Stage 3
- **Brief requirement:** Comment CRUD
- **API:** `GET /posts/{postId}/comments`
- **Page:** /posts/{postId} page (comment section)

**Acceptance criteria**

- **Given** I open a post  
  **When** its comments load  
  **Then** I see each comment's text, author, time and an 'edited' marker if changed, oldest first
- **Given** the post has no comments  
  **When** the comments load  
  **Then** I see 'No comments yet'
- **Given** the post doesn't exist or was deleted  
  **When** its comments are requested  
  **Then** the API returns 404

### US-18

**As a registered user, I want to comment on a post so that I can reply to the discussion.**

- **Priority:** Must
- **Stage:** Stage 3
- **Brief requirement:** Comment CRUD
- **API:** `POST /posts/{postId}/comments`
- **Page:** /posts/{postId} page (comment box)

**Acceptance criteria**

- **Given** I am logged in and viewing a post  
  **When** I submit a comment of 1-10,000 characters  
  **Then** it appears at the bottom with my display name/username
- **Given** the comment is empty or over 10,000 characters  
  **When** I submit  
  **Then** the API returns 400
- **Given** the comment contains an emoji, or has only invisible characters  
  **When** I submit  
  **Then** the API returns 400 and I see the rule
- **Given** the post doesn't exist or was deleted  
  **When** I submit  
  **Then** the API returns 404
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

### US-19

**As a comment author, I want to edit my own comment so that I can correct what I said.**

- **Priority:** Must
- **Stage:** Stage 3
- **Brief requirement:** Comment CRUD
- **API:** `PATCH /comments/{commentId}`
- **Page:** /posts/{postId} page (Edit on comment, author only)

**Acceptance criteria**

- **Given** I wrote the comment  
  **When** I save new text of 1-10,000 characters  
  **Then** it is updated and shows 'edited'
- **Given** the new text is empty or over 10,000 characters  
  **When** I save  
  **Then** the API returns 400 and nothing changes
- **Given** the new text contains an emoji, or has only invisible characters  
  **When** I save  
  **Then** the API returns 400 and nothing changes
- (Not the owner: see the ownership story.)
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

### US-20

**As a comment author, I want to delete my own comment so that I can take back something I no longer want to say.**

- **Priority:** Must
- **Stage:** Stage 3
- **Brief requirement:** Comment CRUD
- **API:** `DELETE /comments/{commentId}`
- **Page:** /posts/{postId} page (Delete on comment, author only)

**Acceptance criteria**

- **Given** I wrote the comment  
  **When** I confirm 'Delete'  
  **Then** it is permanently removed and no longer shown under the post
- **Given** I am not logged in  
  **When** I send the request  
  **Then** the API returns 401 and nothing changes

## Authentication

### US-21

**As a guest, I want to sign in with my Google account so that I don't need to create and remember another password.**

- **Priority:** Could
- **Stage:** Stage 4
- **Brief requirement:** Extra feature
- **API:** `GET /auth/google`, `GET /auth/google/callback`
- **Page:** /login page ('Continue with Google' button); /register page ('Continue with Google' button)

**Acceptance criteria**

- **Given** I am a guest on the login or register page  
  **When** I click 'Continue with Google' and approve access  
  **Then** I return to the forum logged in; if it's my first time, I pick a username (1-30 characters, unique, case-insensitive) before landing on the topic list
- **Given** I have signed in with Google before  
  **When** I do it again  
  **Then** I am logged in to the same account, not a new one
- **Given** I cancel on Google's page, or the returned state value doesn't match  
  **When** I am sent back to the forum  
  **Then** I see 'Google sign-in failed' and no account or session is created
- **Given** I signed up with Google  
  **When** I try to log in with a username and password  
  **Then** I see 'Invalid username or password' (my account has no password)

### US-22

**As a registered user, I want to stay logged in on my device until I log out so that I don't have to keep re-entering my password, and logging out really ends my session.**

- **Priority:** Could
- **Stage:** Stage 4
- **Brief requirement:** Extra feature
- **API:** `POST /auth/refresh`, `POST /auth/logout` (revokes the refresh token)
- **Page:** No page (runs in the background)

This story replaces the 7-day session limit in US-02 with a 30-day refresh token.

**Acceptance criteria**

- **Given** I am logged in  
  **When** my 1-hour access token expires  
  **Then** the app gets a new one with my refresh token, without asking me to log in
- **Given** I have logged out  
  **When** anyone sends my old refresh token  
  **Then** the API returns 401, because logout revoked it on the server
- **Given** a refresh token has already been used once  
  **When** it is sent again  
  **Then** the API returns 401 and all my sessions are ended, since reuse means it was stolen
- **Given** my refresh token is over 30 days old  
  **When** it is used  
  **Then** the API returns 401 and I must log in again
