# pondgrotto

*A small lakehouse.*

`pondgrotto` is a self-contained lakehouse for embedding in other applications. Supports horizontal scaleout with a shared filesystem for locks. Built on [DuckLake](https://ducklake.select/docs/stable/).

# architecture

A `Grotto` is a lakehouse. It holds multiple lakes. It holds a directory that contains locks.

A `Lake` represents a single DuckLake lake. Each lake maintains data in two directories:

* A catalog directory, where catalogs are stored. This wants to be EFS or similar.
* A data directory, which can be on S3 Files and, eventually, direct to S3.


# additional reading

* https://duckdb.org/2024/07/09/memory-management
* https://github.com/werf/lockgate#file-locker