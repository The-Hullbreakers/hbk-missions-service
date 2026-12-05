#!/usr/bin/env python3
"""Seed the HBK catalog collection and First Blood into the local application database."""

import argparse
import json
import os
import sys
from urllib.parse import urlparse

from hbk_catalog import mission_catalogs
from seed_missions import (
    AWS, ROOT, av, key, offer_item, synchronize_collection, versioned,
)


def local_catalog_groups(root):
    return mission_catalogs(root, 'staging')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--endpoint-url', default='http://localhost:8000')
    parser.add_argument('--table', default='hbk-missions-local')
    parser.add_argument('--region', default='us-east-1')
    parser.add_argument('--apply', action='store_true', help='Write; default only validates remote state')
    args = parser.parse_args()
    if urlparse(args.endpoint_url).hostname not in ('localhost', '127.0.0.1', '::1'):
        parser.error('This bootstrap script only supports loopback DynamoDB Local')
    # DynamoDB Local authentication only; never use cloud credentials here.
    os.environ.update(AWS_ACCESS_KEY_ID='dummy', AWS_SECRET_ACCESS_KEY='dummy',
                      AWS_EC2_METADATA_DISABLED='true')
    os.environ.pop('AWS_SESSION_TOKEN', None)
    aws = AWS(args.table, args.region, args.endpoint_url)
    catalogs = local_catalog_groups(ROOT)
    seasons = aws.partition('SEASON')
    active = [s for s in seasons if s.get('State') == av('ACTIVE')]
    if not active and seasons:
        raise ValueError('Existing inactive seasons found; activate a season explicitly before seeding')
    # Validate before bootstrap when there is no season; otherwise collection
    # validation already happens before the first catalog write.
    prevalidated = None
    if not active:
        prevalidated = synchronize_collection(aws, catalogs, apply=False, require_active=False)
    if not active and args.apply:
        season = {**key('SEASON', 'local-training'), 'State': av('ACTIVE'), 'Official': {'BOOL': False}}
        aws.call('put-item', {'TableName': args.table, 'Item': season,
                             'ConditionExpression': 'attribute_not_exists(PK)'})
    before_definitions = {d['SK']['S']: d for d in aws.partition('DEFINITION')} if args.apply else {}
    before_offers = {d['SK']['S']: d for d in aws.partition('OFFER')} if args.apply else {}
    if args.apply:
        collection = synchronize_collection(aws, catalogs, apply=True, require_active=True)
    else:
        collection = prevalidated or synchronize_collection(aws, catalogs, apply=False,
                                                            require_active=False)
    results = collection['catalogs']
    if args.apply:
        stored = {d['SK']['S']: d for d in aws.partition('DEFINITION')}
        stored_offers = {d['SK']['S']: d for d in aws.partition('OFFER')}
        for (_, selected), result in zip(catalogs, results):
            for row in selected:
                prior = before_definitions.get(row['SK']['S'])
                expected_current = prior if prior and prior['Version'] == row['Version'] else row
                if stored.get(row['SK']['S']) != expected_current:
                    raise RuntimeError(f'Definition verification failed: {row["SK"]}')
                historical = versioned(row)
                expected_history = before_definitions.get(historical['SK']['S'], historical)
                if stored.get(historical['SK']['S']) != expected_history:
                    raise RuntimeError('Version verification failed')
                expected = offer_item(row, result['season_id'])
                actual = stored_offers.get(expected['SK']['S'], {})
                prior_offer = before_offers.get(expected['SK']['S'])
                if prior_offer and prior_offer['DefinitionVersion'] == expected['DefinitionVersion']:
                    if actual != prior_offer:
                        raise RuntimeError(f'Offer verification failed: {expected["SK"]}')
                elif any(actual.get(field) != value for field, value in expected.items()):
                    raise RuntimeError(f'Offer verification failed: {expected["SK"]}')
    print(json.dumps({'applied': args.apply, 'endpoint': args.endpoint_url,
                      'table': args.table, 'catalogs': results}, ensure_ascii=False, indent=2))


if __name__ == '__main__':
    try:
        main()
    except (ValueError, RuntimeError) as error:
        print(f'Local seed failed: {error}', file=sys.stderr)
        sys.exit(1)
