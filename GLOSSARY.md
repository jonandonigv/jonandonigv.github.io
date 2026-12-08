# Content model

The vocabulary of the site's writing. Every post does one job, and the job decides its type.

## Post types

**Blog**:
A general post — anything from a technical walkthrough to a random thought. The catch-all type when a post is neither an argument-driven essay nor a dated snapshot.
_Avoid_: article, post, deepdive

**Essay**:
A post whose spine is an argument or an exploration rather than an artifact. Test: strip the code — if the argument still stands, it's an essay; if the post collapses, it's a blog.
_Avoid_: opinion piece, article, blog post

**Now**:
A dated snapshot of what the author is working on, reading, and planning next.
_Avoid_: status update, changelog

## Publication states

**Draft**:
A post withheld from publication. A state, not a post type: a draft keeps the type of the job it does.
_Avoid_: unpublished post, WIP

## Showcase

**Project**:
A piece of the author's work presented on the site, with or without linked blog posts.
_Avoid_: portfolio item, entry

**Linked post**:
A blog or essay attached to a showcased project via its `project:` field.
_Avoid_: project write-up, case study"

## Deployment

**Deployment**:
One build of the site, created from a specific commit and served at its own URL.
_Avoid_: release, build

**Preview deployment**:
A deployment built from a commit that is not on the production branch, where a change is inspected before it ships. It may carry drafts and is excluded from search engines.
_Avoid_: staging, test site

**Production deployment**:
The deployment currently served at the production domain. Exactly one is current at a time.
_Avoid_: live site, prod build

**Production branch**:
The branch whose deployments become production deployments. Only one branch holds this role at a time.
_Avoid_: main branch, release branch

**Promotion**:
Putting a deployment in front of production traffic; here, merging to the production branch. Merging is the whole act — no dashboard step follows it.
_Avoid_: promote to production (the rebuild-based action), go live

**Rollback**:
Pointing the production domain back at the immediately previous production deployment without a rebuild, and suspending promotion until undone.
_Avoid_: revert, undo deploy
