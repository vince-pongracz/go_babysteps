# Notes

## Small glitch -- unreasonable issue mark

The error may come from `gopls`, the Go language server in VS Code. 
The `validators/` folder was created later, after `gopls` had already loaded the project.
On Windows, `gopls` sometimes doesn't notice a new package folder, so it keeps saying no module provides that package.

--> Restart Go language server
