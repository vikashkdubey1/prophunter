using System.Runtime.CompilerServices;

// Lets the EditMode test assembly reach internal test-only helpers
// (e.g. PropRegistry.SetActiveForTests, PropDefinition.SetTestData)
// without exposing them as part of the public PropHunt API.
[assembly: InternalsVisibleTo("PropHunt.Tests")]
