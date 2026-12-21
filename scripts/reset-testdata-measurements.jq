# Generate the measurements for one user from the manifest.
#
# The readings follow a smooth curve towards the target values, with
# deterministic noise and the occasional water-weight spike. Daily users miss
# some days, weekly users only weigh once a week; both log waist every two
# weeks and steps for the last 60 days. The output is a TSV with date, weight,
# height, waist and steps columns, oldest first.

def rnd($x):
  ((($x * 12.9898) | sin) * 43758.5453) | . - floor;

def seed($s):
  reduce ($s | explode[]) as $c (7; (. * 31 + $c) % 2147483647);

def eased($p; $k):
  (1 - ((-$k * $p) | exp)) / (1 - ((-$k) | exp));

def round1($v): ($v * 10 | round) / 10;
def round10($v): ($v / 10 | round) * 10;

. as $manifest
| (now | floor) as $now
| $manifest.users[]
| select(.measurements != null and .username == $user)
| . as $account
| $account.measurements as $cfg
| ($cfg.days) as $days
| seed($account.username) as $seed
| range(0; $days) as $k
| ($days - 1 - $k) as $ago
| ($now - $ago * 86400) as $ts
| eased($k / ($days - 1); 1) as $weightEase
| (($ts | strflocaltime("%u")) | tonumber) as $dow
| ($ago % 14 == 0) as $waistDay
| (
  if $cfg.cadence == "weekly" then
    ($ago % 7 == 0)
  else
    ($ago == 0 or $waistDay or rnd($k * 11 + $seed + 5) > 0.16)
  end
) as $weightDay
| select($weightDay)
| round1(
  $cfg.weight[0]
  + ($cfg.weight[1] - $cfg.weight[0]) * $weightEase
  + (rnd($k * 2 + $seed) + rnd($k * 2 + 1 + $seed) - 1) * ($cfg.weight_noise // 0.7)
  + 0.20 * (((($k / 9) + $seed) | sin))
  + (if rnd($k * 7 + $seed + 3) > 0.96 then 1.1 else 0 end)
) as $weight
| (
  if $waistDay then
    round1(
      $cfg.waist[0]
      + ($cfg.waist[1] - $cfg.waist[0]) * eased($k / ($days - 1); 1.5)
      + (rnd($k * 3 + $seed + 2) - 0.5) * 0.9
    )
  else 0
  end
) as $waist
| (if $k == 0 or $waistDay or $ago == 0 then $cfg.height else 0 end) as $height
| (
  if $ago <= 60 then
    round10(
      $cfg.steps[0]
      + ($cfg.steps[1] - $cfg.steps[0]) * rnd($k * 17 + $seed + 4)
      + (if $dow >= 6 then 1200 else 0 end)
    )
  else 0
  end
) as $steps
| [$ts | strflocaltime("%Y-%m-%d"), $weight, $height, $waist, $steps]
| @tsv
