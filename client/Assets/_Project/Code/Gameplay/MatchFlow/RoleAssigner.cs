using System;
using System.Collections.Generic;

namespace PropHunt.Gameplay.MatchFlow
{
    /// <summary>
    /// Server-only deterministic role assignment. Same inputs (player set +
    /// hunters count + seed) always produce the same mapping, so re-running
    /// after a desync recovery yields the same roles every machine agreed on.
    /// </summary>
    public static class RoleAssigner
    {
        /// <summary>
        /// Assigns the first <paramref name="huntersPerMatch"/> shuffled
        /// players as <see cref="MatchRole.Hunter"/> and the rest as
        /// <see cref="MatchRole.Prop"/>. Allocations are bounded to the
        /// returned dictionary plus one shuffle scratch list — both
        /// O(playerCount).
        /// </summary>
        public static Dictionary<int, MatchRole> Assign(
            IReadOnlyList<int> clientIds,
            int huntersPerMatch,
            int seed)
        {
            if (clientIds == null) throw new ArgumentNullException(nameof(clientIds));

            int count = clientIds.Count;
            Dictionary<int, MatchRole> result = new Dictionary<int, MatchRole>(count);
            if (count == 0) return result;

            int hunters = Math.Min(Math.Max(0, huntersPerMatch), count);

            // Fisher-Yates over an index permutation drawn from a seeded
            // System.Random. We shuffle indices (not the input list) to keep
            // the input read-only and so callers don't have to copy.
            int[] order = new int[count];
            for (int i = 0; i < count; i++) order[i] = i;

            Random random = new Random(seed);
            for (int i = count - 1; i > 0; i--)
            {
                int j = random.Next(0, i + 1);
                int tmp = order[i];
                order[i] = order[j];
                order[j] = tmp;
            }

            for (int rank = 0; rank < count; rank++)
            {
                int playerIdx = order[rank];
                MatchRole role = rank < hunters ? MatchRole.Hunter : MatchRole.Prop;
                result[clientIds[playerIdx]] = role;
            }
            return result;
        }
    }
}
