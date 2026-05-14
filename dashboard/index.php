<?php

declare(strict_types=1);

require_once __DIR__ . '/api.php';

// --- Input ---
$q     = trim($_GET['q'] ?? '');
$type  = in_array($_GET['type'] ?? '', ['video', 'article'], true) ? $_GET['type'] : '';
$sort  = in_array($_GET['sort'] ?? '', ['score', 'relevance'], true) ? ($_GET['sort'] ?? 'score') : 'score';
$page  = max(1, (int)($_GET['page'] ?? 1));
$limit = 20;

// --- Sync trigger ---
$syncMessage = null;
if (isset($_POST['sync'])) {
    $result = api_sync();
    $syncMessage = $result !== null ? 'Sync completed.' : 'Sync failed.';
}

// --- Search ---
$result     = null;
$error      = null;
$totalPages = 1;

if ($q !== '') {
    $result = api_search($q, $type, $sort, $page, $limit);
    if ($result === null) {
        $error = 'Could not connect to the API.';
    } else {
        $totalCount = (int)($result['total_count'] ?? 0);
        $totalPages = $totalCount > 0 ? (int)ceil($totalCount / $limit) : 1;
    }
}

// --- Helpers ---
function h(string $s): string
{
    return htmlspecialchars($s, ENT_QUOTES, 'UTF-8');
}

function type_badge(string $type): string
{
    $class = $type === 'video' ? 'badge-video' : 'badge-article';
    return '<span class="badge ' . $class . '">' . h($type) . '</span>';
}

function format_date(string $date): string
{
    try {
        $d = new DateTimeImmutable($date);
        return $d->format('Y-m-d');
    } catch (Exception) {
        return $date;
    }
}
?>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Content Search</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
<div class="container">
    <header>
        <h1>Content Search</h1>
        <form method="post" class="sync-form">
            <button type="submit" name="sync" value="1">Sync Providers</button>
        </form>
    </header>

    <?php if ($syncMessage): ?>
        <div class="message"><?= h($syncMessage) ?></div>
    <?php endif; ?>

    <form method="get" class="search-form">
        <input
            type="text"
            name="q"
            value="<?= h($q) ?>"
            placeholder="Search content..."
            autofocus
        >
        <select name="type">
            <option value="" <?= $type === '' ? 'selected' : '' ?>>All Types</option>
            <option value="video"   <?= $type === 'video'   ? 'selected' : '' ?>>Video</option>
            <option value="article" <?= $type === 'article' ? 'selected' : '' ?>>Article</option>
        </select>
        <select name="sort">
            <option value="score"     <?= $sort === 'score'     ? 'selected' : '' ?>>By Score</option>
            <option value="relevance" <?= $sort === 'relevance' ? 'selected' : '' ?>>By Relevance</option>
        </select>
        <button type="submit">Search</button>
    </form>

    <?php if ($error): ?>
        <div class="error"><?= h($error) ?></div>
    <?php elseif ($result !== null): ?>
        <div class="result-meta">
            <?php $count = (int)($result['total_count'] ?? 0); ?>
            <?= $count ?> result<?= $count !== 1 ? 's' : '' ?> found
        </div>

        <?php if (!empty($result['items'])): ?>
            <table>
                <thead>
                    <tr>
                        <th>Title</th>
                        <th>Type</th>
                        <th>Score</th>
                        <th>Published</th>
                        <th>Tags</th>
                    </tr>
                </thead>
                <tbody>
                <?php foreach ($result['items'] as $item): ?>
                    <tr>
                        <td><?= h($item['title'] ?? '') ?></td>
                        <td><?= type_badge($item['type'] ?? '') ?></td>
                        <td><?= number_format((float)($item['score'] ?? 0), 2) ?></td>
                        <td><?= h(format_date($item['published_at'] ?? '')) ?></td>
                        <td class="tags">
                            <?php foreach ($item['tags'] ?? [] as $tag): ?>
                                <span class="tag"><?= h($tag) ?></span>
                            <?php endforeach; ?>
                        </td>
                    </tr>
                <?php endforeach; ?>
                </tbody>
            </table>

            <?php if ($totalPages > 1): ?>
                <nav class="pagination">
                    <?php for ($p = 1; $p <= $totalPages; $p++): ?>
                        <?php $params = http_build_query(['q' => $q, 'type' => $type, 'sort' => $sort, 'page' => $p]); ?>
                        <a href="?<?= $params ?>" class="<?= $p === $page ? 'active' : '' ?>"><?= $p ?></a>
                    <?php endfor; ?>
                </nav>
            <?php endif; ?>

        <?php else: ?>
            <div class="empty">No results found for <strong><?= h($q) ?></strong>.</div>
        <?php endif; ?>
    <?php endif; ?>
</div>
</body>
</html>