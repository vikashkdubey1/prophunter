using System.Collections.Generic;
using System.Linq;
using NUnit.Framework;
using PropHunt.Gameplay.MatchFlow;

namespace PropHunt.Tests.MatchFlow
{
    public class RoleAssignerTests
    {
        private static List<int> TwelvePlayers() => Enumerable.Range(1000, 12).ToList();

        [Test]
        public void Assign_SameInputsAndSeed_ProducesIdenticalAssignment()
        {
            List<int> players = TwelvePlayers();
            Dictionary<int, MatchRole> a = RoleAssigner.Assign(players, huntersPerMatch: 4, seed: 42);
            Dictionary<int, MatchRole> b = RoleAssigner.Assign(players, huntersPerMatch: 4, seed: 42);

            Assert.AreEqual(a.Count, b.Count);
            foreach (KeyValuePair<int, MatchRole> kv in a)
            {
                Assert.IsTrue(b.TryGetValue(kv.Key, out MatchRole bRole), $"Missing key {kv.Key} in second assignment");
                Assert.AreEqual(kv.Value, bRole, $"Role mismatch for client {kv.Key}");
            }
        }

        [Test]
        public void Assign_TwelvePlayersFourHunters_ProducesExactly_4Hunters_8Props()
        {
            List<int> players = TwelvePlayers();
            Dictionary<int, MatchRole> assignment = RoleAssigner.Assign(players, huntersPerMatch: 4, seed: 1);

            Assert.AreEqual(4, assignment.Values.Count(r => r == MatchRole.Hunter));
            Assert.AreEqual(8, assignment.Values.Count(r => r == MatchRole.Prop));
        }

        [Test]
        public void Assign_EveryInputClient_GetsExactlyOneRole()
        {
            List<int> players = TwelvePlayers();
            Dictionary<int, MatchRole> assignment = RoleAssigner.Assign(players, huntersPerMatch: 4, seed: 7);

            Assert.AreEqual(players.Count, assignment.Count, "Assignment count must match input player count");
            foreach (int id in players)
            {
                Assert.IsTrue(assignment.ContainsKey(id), $"Missing assignment for client {id}");
                Assert.AreNotEqual(MatchRole.None, assignment[id], $"Client {id} got MatchRole.None");
            }
        }
    }
}
