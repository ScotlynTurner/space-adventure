# Space Adventure

With so many mind-numbing apps today that only allow you to meet one boring objective, it's important to keep your mind 
creatively engaged. That's why Space Adventure allows users to explore a virtual world through exploring different 
choices. Each decision leads to another, and when your path reaches an ending you are rewarded with an achievement. 
Then, you can begin again to choose a different course, gaining a new achievement each time you finish a path.

This site can be found at [https://space-adventure-ewli.onrender.com](https://space-adventure-ewli.onrender.com).

## Goals
- Secure login
- Ability to select path options
- Background images that are related to the option selected
- New endings discovered are stored in achievements page
- Choice to play again once an ending is reached
- Database storage for users, story points, and achievements

## Technology Stack
- **Go**: Server-side rendering, business logic
- **Template**: Layout formatting and display
- **CSS**: Application styling that is user-friendly and accessible
- **Supabase:** Postgres database and REST API

## Story storage

The tables for the current models (`"User"`, `"UserAchievement"`, `"Achievement"`, `"Story"`, `"Ending"`, `"Option"`, and `"StoryOption"`) are defined in [`supabase/schema.sql`](supabase/schema.sql). Run it in the Supabase SQL Editor for a new database. Set `SUPABASE_URL` and `SUPABASE_SECRET_KEY` in the server environment, then initialize `store.NewSupabaseStore` and provide it to the story, achievement, and authentication services. `SESSION_SECRET` is optional; when omitted, the server derives its session signing key from the Supabase secret key. Keep secrets on the server and out of source control; the Supabase key bypasses row-level security and is not used by browser code.

Login and registration use `AuthService`; passwords are stored as salted Argon2id hashes, and successful authentication sets a signed, HTTP-only session cookie. Guests can play but do not earn saved achievements. On an ending page, `AchievementService` checks `"UserAchievement"` for the signed-in user's achievement and inserts a row with the current UTC timestamp if one does not exist.

Story page requests flow from the controller to `StoryService`, which validates IDs and calls its `StoryStore` interface. `SupabaseStore` implements that interface and shares a table-agnostic PostgREST request helper for storage operations. The service loads a story's option links from `"StoryOption"` and fetches the matching rows from `"Option"`, then the controller maps the result into page data. Selecting an option posts its ID; the service confirms that it belongs to the current story and resolves its destination. A missing next story ID uses ending 1 unless the option specifies an ending ID. The service confirms that ending exists before the controller redirects to an ending page with no options. Story writes should only be exposed through routes protected by application authorization. The schema file creates tables but does not migrate an already-created `public.stories` table from the previous text-ID layout.

![Database](design/db_erd.png)

![System Design](design/system-design.png)

### Story editor

Sign in as `admin` and open `/admin`. If you need to set up the account, register an account you control under another name and rename it to `admin` in the Supabase `User` table. Public registration reserves the `admin` username. The editor writes to the existing `Story`, `Option`, and `StoryOption` tables over the Supabase REST API.

Use **Add option** on any story page to create and link a choice. You can enter an existing story ID, an ending ID, or leave both empty. **Add story** appears beside choices without a next story. It creates and opens a new scene and clears any ending previously assigned to the choice.

## User Interface Design
### Menu
![Menu Page](design/menu.png)

### Story
![Story Pages](design/story.png)

### Ending
![Ending Pages](design/ending.png)

### Achievements
![Achievements Page](design/achievements.png)

## Log

| Date     | Task                                          | Hours |
|:---------|:----------------------------------------------|:-----:|
| 11/17/26 | Setup repo, decide on a project and stack     |   1   |
| 11/19/26 | Diagram design and update documentation       |   2   |
| 11/24/26 | Create foundation server                      |   3   |
| 11/24/26 | Work on styling                               |   1   |
| 11/30/26 | Research Firestore                            |   1   |
| 12/1/26  | Setup Supabase and add testing data           |   3   |
| 12/1/26  | Re-create ERD based on new model              |   1   |
| 12/2/26  | Fixing bugs                                   |   3   |
| 12/3/26  | Story API calls                               |   1   |
| 12/4/26  | Achievement API calls                         |   1   |
| 12/6/26  | Authentication setup                          |   2   |
| 12/8/26  | Styling/layout fixes                          |   5   |
| 12/10/26 | Create and add media into bucket              |   1   |
| 12/10/26 | Deployment                                    |   1   |
| 12/10/26 | Adding more story points (written, not in db) |   4   |
|          | Total                                         |  30   |

### Tasks

Additional features to implement in the future:
- admin page with ability to change story points easily in the database
- story map with checkpoints
- artwork for each story, ending, and achievement
- more security/stop cheating
- add more story parts (some is written down, I just need to get it into the database)
