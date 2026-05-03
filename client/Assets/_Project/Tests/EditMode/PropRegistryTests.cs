using NUnit.Framework;
using PropHunt.Gameplay.PropTransform;
using UnityEngine;

namespace PropHunt.Tests.PropTransform
{
    public class PropRegistryTests
    {
        private PropDefinition _def;
        private PropRegistry _registry;

        [SetUp]
        public void SetUp()
        {
            _def = ScriptableObject.CreateInstance<PropDefinition>();
            _def.SetTestData(id: 7, displayName: "TestCrate");

            _registry = ScriptableObject.CreateInstance<PropRegistry>();
            _registry.AddForTests(_def);

            PropRegistry.SetActiveForTests(_registry);
        }

        [TearDown]
        public void TearDown()
        {
            PropRegistry.SetActiveForTests(null);
            if (_registry != null) Object.DestroyImmediate(_registry);
            if (_def != null) Object.DestroyImmediate(_def);
        }

        [Test]
        public void TryGet_ReturnsTrue_AndDefinition_ForRegisteredId()
        {
            Assert.IsTrue(PropRegistry.TryGet(7, out PropDefinition found));
            Assert.AreSame(_def, found);
        }

        [Test]
        public void TryGet_ReturnsFalse_AndNull_ForUnregisteredId()
        {
            Assert.IsFalse(PropRegistry.TryGet(99, out PropDefinition found));
            Assert.IsNull(found);
        }
    }
}
