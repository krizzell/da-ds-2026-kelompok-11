"""Entry point PG-003. See scripts/Data-PG003.ps1 for snapshot extraction."""
if __package__:
    from .build_final_warehouse import main
else:
    from build_final_warehouse import main

if __name__ == "__main__":
    main()
