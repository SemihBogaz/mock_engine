<?php

declare(strict_types=1);

/**
 * Go API wrapper functions.
 * All requests go through the GO_API_URL environment variable.
 */

function api_base_url(): string
{
    return rtrim(getenv('GO_API_URL') ?: 'http://localhost:8080', '/');
}

/**
 * Makes a GET request to the Go API and returns decoded JSON.
 * Returns null on failure.
 */
function api_get(string $path, array $params = []): ?array
{
    $url = api_base_url() . $path;
    if (!empty($params)) {
        $url .= '?' . http_build_query($params);
    }

    $ctx = stream_context_create([
        'http' => [
            'method'  => 'GET',
            'timeout' => 10,
            'header'  => "Accept: application/json\r\n",
        ],
    ]);

    $body = @file_get_contents($url, false, $ctx);
    if ($body === false) {
        return null;
    }

    return json_decode($body, true) ?? null;
}

/**
 * Makes a POST request to the Go API and returns decoded JSON.
 */
function api_post(string $path): ?array
{
    $url = api_base_url() . $path;

    $ctx = stream_context_create([
        'http' => [
            'method'  => 'POST',
            'timeout' => 30,
            'header'  => "Accept: application/json\r\nContent-Length: 0\r\n",
            'content' => '',
        ],
    ]);

    $body = @file_get_contents($url, false, $ctx);
    if ($body === false) {
        return null;
    }

    return json_decode($body, true) ?? null;
}

/**
 * Searches content via the Go API.
 */
function api_search(string $q, string $type = '', string $sort = 'score', int $page = 1, int $limit = 20): ?array
{
    $params = ['q' => $q, 'sort' => $sort, 'page' => $page, 'limit' => $limit];
    if ($type !== '') {
        $params['type'] = $type;
    }
    return api_get('/api/v1/search', $params);
}

/**
 * Triggers a manual sync via the Go API.
 */
function api_sync(): ?array
{
    return api_post('/api/v1/sync');
}

/**
 * Returns the health status of the Go API.
 */
function api_health(): ?array
{
    return api_get('/health');
}