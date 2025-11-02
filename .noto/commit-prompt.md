# Commit Message Guidelines

## Format
Uses a simplified conventional commits format: `type: description`

## Style Rules
- **Tense**: Imperative/present ("add", "move", "implement")
- **Capitalization**: Lowercase first letter
- **Length**: Concise, typically under 50 characters
- **Tone**: Technical

## Commit Types
- `feat`: Adding a new feature
- `fix`: Fixing a bug
- `refactor`: Refactoring code (no feature change)
- `docs`: Documentation changes
- `test`: Adding or modifying tests
- `chore`: Repository maintenance or tooling changes

## Scope Usage
No scopes used. Descriptions directly follow the commit type.

## Description Patterns
Starts with an action verb (add, move, implement). Focuses on what was changed or added. Specifies the area or component affected.

## Examples from History
- docs: add initial README
- refactor: move jarparser package files to root
- feat: implement bytecode parsing