import tomllib, sys, pathlib

for f in pathlib.Path('config').rglob('*.toml'):
    try:
        tomllib.load(f.open('rb'))
        print(f'OK {f}')
    except Exception as e:
        print(f'ERROR {f}: {e}')
        sys.exit(1)
print('all TOML files valid')