# Content model

The vocabulary of the site's writing. Every post does one job, and the job decides its type.

## Post types

**Deepdive**:
A post that explains how something works, with the artifact — code, protocol, system — as its spine.
_Avoid_: technical essay, tutorial, explainer

**Essay**:
A post whose spine is an argument or an exploration rather than an artifact. Test: strip the code — if the argument still stands, it's an essay; if the post collapses, it's a deepdive.
_Avoid_: opinion piece, article, blog post

**Project post**:
A post accounting for something the author built, optionally linked to a showcased project. Framed as "what I built and why"; a post that explains a technique independently of ownership is a deepdive.
_Avoid_: project write-up, case study

**Now**:
A dated snapshot of what the author is working on, reading, and planning next.
_Avoid_: status update, changelog

**Series**:
An ordered set of project posts that together form the canonical write-up for one project.
_Avoid_: collection, sequence

**Write-up**:
The post or series that accounts for a showcased project, linked from that project's card. A series is the canonical write-up when one exists; otherwise the newest standalone project post is.
_Avoid_: project doc, case study, article

## Publication states

**Draft**:
A post withheld from publication. A state, not a post type: a draft keeps the type of the job it does.
_Avoid_: unpublished post, WIP

## Showcase

**Project**:
A piece of the author's work presented on the site, with or without a write-up.
_Avoid_: portfolio item, entry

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
